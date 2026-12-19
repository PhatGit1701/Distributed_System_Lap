package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"sync"
	"time"
)

type Entry struct {
	Value       string `json:"value"`
	Version     int    `json:"version"`
	IsTombstone bool   `json:"is_tombstone"`
}

type GossipRPC struct {
	Type  string           `json:"type"` // GET, PUT, GOSSIP_SYNC
	Key   string           `json:"key"`
	Entry Entry            `json:"entry"`
	Store map[string]Entry `json:"store"`
}

type QuorumNode struct {
	Name  string
	Addr  string
	Peers []string
	mu    sync.Mutex
	Store map[string]Entry
	stop  chan struct{}
	ln    net.Listener
}

func NewQuorumNode(name string) *QuorumNode {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	n := &QuorumNode{
		Name:  name,
		Addr:  ln.Addr().String(),
		Store: make(map[string]Entry),
		stop:  make(chan struct{}),
		ln:    ln,
	}
	go n.serve()
	return n
}

func (n *QuorumNode) Close() {
	close(n.stop)
	_ = n.ln.Close()
}

func (n *QuorumNode) copyStoreLocked() map[string]Entry {
	cp := make(map[string]Entry, len(n.Store))
	for k, v := range n.Store {
		cp[k] = v
	}
	return cp
}

func (n *QuorumNode) mergeLocked(incoming map[string]Entry) bool {
	changed := false
	for k, inc := range incoming {
		cur, ok := n.Store[k]
		if !ok || inc.Version > cur.Version {
			n.Store[k] = inc
			changed = true
		}
	}
	return changed
}

func (n *QuorumNode) serve() {
	for {
		conn, err := n.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req GossipRPC
			if json.NewDecoder(c).Decode(&req) != nil {
				return
			}
			n.mu.Lock()
			defer n.mu.Unlock()

			switch req.Type {
			case "GET":
				_ = json.NewEncoder(c).Encode(GossipRPC{Entry: n.Store[req.Key]})
			case "PUT":
				if req.Entry.Version > n.Store[req.Key].Version {
					n.Store[req.Key] = req.Entry
				}
				_ = json.NewEncoder(c).Encode(GossipRPC{Entry: n.Store[req.Key]})
			case "GOSSIP_SYNC":
				// Push-Pull: nhận state của bạn để merge, đồng thời gửi trả state mới nhất của mình
				n.mergeLocked(req.Store)
				_ = json.NewEncoder(c).Encode(GossipRPC{Store: n.copyStoreLocked()})
			}
		}(conn)
	}
}

func callNode(addr string, req GossipRPC) (GossipRPC, error) {
	conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err != nil {
		return GossipRPC{}, err
	}
	defer conn.Close()
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return GossipRPC{}, err
	}
	var resp GossipRPC
	err = json.NewDecoder(conn).Decode(&resp)
	return resp, err
}

// PushPullOnce thực hiện 1 vòng trao đổi Push-Pull Anti-Entropy giữa 2 replica
func (n *QuorumNode) PushPullOnce(peerAddr string) {
	n.mu.Lock()
	snapshot := n.copyStoreLocked()
	n.mu.Unlock()

	resp, err := callNode(peerAddr, GossipRPC{Type: "GOSSIP_SYNC", Store: snapshot})
	if err == nil {
		n.mu.Lock()
		n.mergeLocked(resp.Store)
		n.mu.Unlock()
	}
}

func (n *QuorumNode) StartPeriodicGossip(interval time.Duration) {
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-n.stop:
				return
			case <-t.C:
				if len(n.Peers) > 0 {
					peer := n.Peers[rand.Intn(len(n.Peers))]
					n.PushPullOnce(peer)
				}
			}
		}
	}()
}

// ValidateQuorum kiểm tra 2 bất đẳng thức Gifford: NR + NW > N và 2*NW > N
func ValidateQuorum(total, nr, nw int) error {
	if nr+nw <= total || 2*nw <= total {
		return fmt.Errorf("cấu hình Quorum không hợp lệ (N=%d, NR=%d, NW=%d)", total, nr, nw)
	}
	return nil
}

func QuorumRead(nodes []*QuorumNode, nr int, key string) Entry {
	var best Entry
	for i := 0; i < nr; i++ {
		resp, err := callNode(nodes[i].Addr, GossipRPC{Type: "GET", Key: key})
		if err == nil && resp.Entry.Version > best.Version {
			best = resp.Entry
		}
	}
	return best
}

func QuorumWrite(nodes []*QuorumNode, nr, nw int, key, val string, tombstone bool) Entry {
	latest := QuorumRead(nodes, nr, key)
	nextEntry := Entry{Value: val, Version: latest.Version + 1, IsTombstone: tombstone}
	for i := 0; i < nw; i++ {
		_, _ = callNode(nodes[i].Addr, GossipRPC{Type: "PUT", Key: key, Entry: nextEntry})
		fmt.Printf("  [%s] Write ACK Ver %d (tombstone=%v)\n", nodes[i].Name, nextEntry.Version, tombstone)
	}
	return nextEntry
}

func runGossipQuorumDemo() (string, bool) {
	const N, NR, NW = 5, 3, 3
	if err := ValidateQuorum(N, NR, NW); err != nil {
		panic(err)
	}

	var nodes []*QuorumNode
	for i := 1; i <= N; i++ {
		nd := NewQuorumNode(fmt.Sprintf("S%d", i))
		defer nd.Close()
		nodes = append(nodes, nd)
	}
	for i, nd := range nodes {
		for j, other := range nodes {
			if i != j {
				nd.Peers = append(nd.Peers, other.Addr)
			}
		}
	}

	// 1. Ghi với Write Quorum NW=3 -> S1..S3 có Ver 1, S4 & S5 vẫn Ver 0
	fmt.Printf("[CLIENT] Write key='user1' val='Bob' (NW=%d, NR=%d)\n", NW, NR)
	QuorumWrite(nodes, NR, NW, "user1", "Bob", false)
	fmt.Println("[SYSTEM] Write Committed on S1..S3. S4 and S5 are stale (Ver 0).")

	// 2. Gossip Push-Pull chủ động từ S3 sang S4
	fmt.Println("[GOSSIP] S3 initiates Push-Pull Anti-Entropy with S4...")
	nodes[2].PushPullOnce(nodes[3].Addr)
	s4Entry := QuorumRead([]*QuorumNode{nodes[3]}, 1, "user1")
	fmt.Printf("[S4] Memory State Updated -> key='user1' val='%s' (Ver %d)\n", s4Entry.Value, s4Entry.Version)

	// 3. Xóa bằng Tombstone (Death Certificate) Ver 2 để dữ liệu cũ không sống lại
	fmt.Println("[CLIENT] Delete key='user1' -> Written as Tombstone (Ver 2)")
	QuorumWrite(nodes, NR, NW, "user1", "", true)

	// 4. Bật Gossip định kỳ cho tất cả 5 node tự hội tụ về Tombstone Ver 2
	for _, nd := range nodes {
		nd.StartPeriodicGossip(40 * time.Millisecond)
	}
	time.Sleep(250 * time.Millisecond)

	allConverged := true
	for _, nd := range nodes {
		nd.mu.Lock()
		e := nd.Store["user1"]
		nd.mu.Unlock()
		if e.Version != 2 || !e.IsTombstone {
			allConverged = false
		}
	}
	fmt.Printf("[SYSTEM] All 5 nodes converged via Tombstone gossip = %v\n", allConverged)
	return s4Entry.Value, allConverged
}

func main() {
	fmt.Println("=== LAB 08: DISTRIBUTED GOSSIP & GIFFORD QUORUM SIMULATOR ===")
	runGossipQuorumDemo()
}
