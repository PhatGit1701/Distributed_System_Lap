package main

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type Msg struct {
	Type string `json:"type"` // PING, ALIVE, ELECTION, OK, COORDINATOR
	From int    `json:"from"`
}

type BullyNode struct {
	ID       int
	Peers    map[int]string // ID -> địa chỉ TCP
	mu       sync.Mutex
	leaderID int
	alive    bool
	electing bool
	ln       net.Listener
}

func NewBullyNode(id int, initialLeader int) (*BullyNode, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	n := &BullyNode{
		ID:       id,
		Peers:    make(map[int]string),
		leaderID: initialLeader,
		alive:    true,
		ln:       ln,
	}
	go n.serve()
	return n, nil
}

func (n *BullyNode) Addr() string { return n.ln.Addr().String() }

func (n *BullyNode) Crash() {
	n.mu.Lock()
	n.alive = false
	n.mu.Unlock()
	_ = n.ln.Close()
}

func (n *BullyNode) Leader() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.leaderID
}

func (n *BullyNode) serve() {
	for {
		conn, err := n.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			n.mu.Lock()
			isAlive := n.alive
			n.mu.Unlock()
			if !isAlive {
				return
			}
			var req Msg
			if json.NewDecoder(c).Decode(&req) != nil {
				return
			}
			switch req.Type {
			case "PING":
				_ = json.NewEncoder(c).Encode(Msg{Type: "ALIVE", From: n.ID})
			case "ELECTION":
				fmt.Printf("[P%d] Recv ELECTION from P%d -> Reply OK\n", n.ID, req.From)
				_ = json.NewEncoder(c).Encode(Msg{Type: "OK", From: n.ID})
				go n.StartElection()
			case "COORDINATOR":
				n.mu.Lock()
				n.leaderID = req.From
				n.electing = false
				n.mu.Unlock()
				_ = json.NewEncoder(c).Encode(Msg{Type: "OK", From: n.ID})
			}
		}(conn)
	}
}

func sendTCP(addr string, m Msg) (Msg, error) {
	conn, err := net.DialTimeout("tcp", addr, 150*time.Millisecond)
	if err != nil {
		return Msg{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(150 * time.Millisecond))
	if err := json.NewEncoder(conn).Encode(m); err != nil {
		return Msg{}, err
	}
	var resp Msg
	err = json.NewDecoder(conn).Decode(&resp)
	return resp, err
}

// CheckLeader gửi heartbeat PING tới leader hiện tại; nếu timeout thì phát động bầu cử Bully
func (n *BullyNode) CheckLeader() {
	n.mu.Lock()
	alive, leader := n.alive, n.leaderID
	addr := n.Peers[leader]
	n.mu.Unlock()
	if !alive || leader == n.ID {
		return
	}
	if _, err := sendTCP(addr, Msg{Type: "PING", From: n.ID}); err != nil {
		fmt.Printf("[P%d] Timeout detected waiting for Leader P%d! Initiating Election...\n", n.ID, leader)
		n.StartElection()
	}
}

// StartElection thực thi thuật toán Bully: hỏi mọi node có ID > n.ID
func (n *BullyNode) StartElection() {
	n.mu.Lock()
	if !n.alive || n.electing {
		n.mu.Unlock()
		return
	}
	n.electing = true
	n.mu.Unlock()

	var higherTargets []string
	var higherIDs []int
	for id := n.ID + 1; id <= len(n.Peers); id++ {
		higherIDs = append(higherIDs, id)
		higherTargets = append(higherTargets, fmt.Sprintf("P%d", id))
	}

	if len(higherTargets) > 0 {
		fmt.Printf("[P%d] Send ELECTION -> %s\n", n.ID, strings.Join(higherTargets, ", "))
	}

	gotOK := false
	for _, hid := range higherIDs {
		resp, err := sendTCP(n.Peers[hid], Msg{Type: "ELECTION", From: n.ID})
		if err == nil && resp.Type == "OK" {
			gotOK = true
		}
	}

	if !gotOK {
		// Không có node ID cao hơn nào trả lời -> tự tuyên bố thắng cử!
		fmt.Printf("[P%d] Timeout waiting for higher nodes -> NEW LEADER!\n", n.ID)
		n.mu.Lock()
		n.leaderID = n.ID
		n.electing = false
		n.mu.Unlock()

		var lowerNames []string
		for id := 1; id < len(n.Peers)+1; id++ {
			if id != n.ID {
				lowerNames = append(lowerNames, fmt.Sprintf("P%d", id))
				_, _ = sendTCP(n.Peers[id], Msg{Type: "COORDINATOR", From: n.ID})
			}
		}
		fmt.Printf("[P%d] Broadcast COORDINATOR victory to %s\n", n.ID, strings.Join(lowerNames, ", "))
	}
}

func runBullyDemo() int {
	const N = 5
	nodes := make(map[int]*BullyNode)
	addrs := make(map[int]string)

	for id := 1; id <= N; id++ {
		nd, err := NewBullyNode(id, 5)
		if err != nil {
			panic(err)
		}
		nodes[id] = nd
		addrs[id] = nd.Addr()
	}
	defer func() {
		for _, nd := range nodes {
			nd.Crash()
		}
	}()

	for id := 1; id <= N; id++ {
		for pid, addr := range addrs {
			nodes[id].Peers[pid] = addr
		}
	}

	fmt.Println("[SYSTEM] Spawned P1..P5 over TCP sockets. Initial Leader = P5.")
	nodes[5].Crash()
	fmt.Println("[SYSTEM] Active Leader P5 terminated.")

	// P2 kiểm tra heartbeat trước, phát hiện P5 chết và khởi động Bully Election
	nodes[2].CheckLeader()
	time.Sleep(350 * time.Millisecond)

	fmt.Printf("[SYSTEM] Election converged: P1..P4 now recognize P%d as Leader.\n", nodes[1].Leader())
	return nodes[1].Leader()
}

func main() {
	fmt.Println("=== LAB 04: DISTRIBUTED LEADER ELECTION (BULLY ALGORITHM) ===")
	runBullyDemo()
}
