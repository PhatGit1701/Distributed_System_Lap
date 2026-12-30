package main

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	rpcTimeout   = 150 * time.Millisecond  // quá thời gian này coi như node kia đã sập
	coordTimeout = 1500 * time.Millisecond // đã nhận OK nhưng chờ mãi không có COORDINATOR -> bầu lại
)

type Msg struct {
	Type string `json:"type"` // PING, ALIVE, ELECTION, OK, COORDINATOR
	From int    `json:"from"`
}

type BullyNode struct {
	ID    int
	peers map[int]string // ID -> địa chỉ TCP, cố định sau khi Start
	ln    net.Listener
	stop  chan struct{}

	mu       sync.Mutex
	leaderID int
	alive    bool
	electing bool
	round    int // tăng mỗi lần bắt đầu/kết thúc bầu cử, để bộ đếm giờ cũ tự vô hiệu
}

func NewBullyNode(id, initialLeader int) (*BullyNode, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	return &BullyNode{ID: id, ln: ln, stop: make(chan struct{}), leaderID: initialLeader, alive: true}, nil
}

// Start mở phục vụ socket và chạy bộ phát hiện lỗi heartbeat (lần PING đầu sau firstBeat)
func (n *BullyNode) Start(peers map[int]string, firstBeat, interval time.Duration) {
	n.peers = peers
	go n.serve()
	go n.heartbeatLoop(firstBeat, interval)
}

// Crash giả lập tiến trình bị kill: đóng socket, dừng heartbeat
func (n *BullyNode) Crash() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.alive {
		n.alive = false
		close(n.stop)
		_ = n.ln.Close()
	}
}

func (n *BullyNode) state() (leader int, alive, electing bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.leaderID, n.alive, n.electing
}

func (n *BullyNode) serve() {
	for {
		conn, err := n.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req Msg
			_ = c.SetDeadline(time.Now().Add(rpcTimeout))
			if json.NewDecoder(c).Decode(&req) != nil {
				return
			}
			if _, alive, _ := n.state(); !alive {
				return
			}
			switch req.Type {
			case "PING":
				_ = json.NewEncoder(c).Encode(Msg{Type: "ALIVE", From: n.ID})
			case "ELECTION":
				fmt.Printf("[P%d] Recv ELECTION from P%d -> Reply OK\n", n.ID, req.From)
				_ = json.NewEncoder(c).Encode(Msg{Type: "OK", From: n.ID})
				go n.challenge(req.From)
			case "COORDINATOR":
				_ = json.NewEncoder(c).Encode(Msg{Type: "OK", From: n.ID})
				if req.From < n.ID { // node yếu hơn tự xưng leader -> "bully" giành lại
					go n.challenge(req.From)
					return
				}
				n.mu.Lock()
				changed := n.leaderID != req.From
				n.leaderID, n.electing = req.From, false
				n.round++
				n.mu.Unlock()
				if changed {
					fmt.Printf("[P%d] Recv COORDINATOR -> Leader = P%d\n", n.ID, req.From)
				}
			}
		}(conn)
	}
}

func send(addr string, m Msg) (Msg, error) {
	conn, err := net.DialTimeout("tcp", addr, rpcTimeout)
	if err != nil {
		return Msg{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(rpcTimeout))
	if err := json.NewEncoder(conn).Encode(m); err != nil {
		return Msg{}, err
	}
	var resp Msg
	err = json.NewDecoder(conn).Decode(&resp)
	return resp, err
}

// heartbeatLoop: phát hiện lỗi TỰ ĐỘNG. Định kỳ PING leader, timeout thì phát động bầu cử.
func (n *BullyNode) heartbeatLoop(firstBeat, interval time.Duration) {
	timer := time.NewTimer(firstBeat)
	defer timer.Stop()
	for {
		select {
		case <-n.stop:
			return
		case <-timer.C:
		}
		if leader, _, electing := n.state(); leader != n.ID && !electing {
			if _, err := send(n.peers[leader], Msg{Type: "PING", From: n.ID}); err != nil {
				// Trong lúc chờ PING có thể đã có leader mới hoặc bầu cử đã chạy -> bỏ qua
				if now, alive, electing := n.state(); alive && now == leader && !electing {
					fmt.Printf("[P%d] Timeout detected! Leader P%d not responding. Initiating Election...\n", n.ID, leader)
					n.StartElection()
				}
			}
		}
		timer.Reset(interval)
	}
}

// challenge: node yếu hơn vừa đòi bầu cử. Nếu mình đã là leader thì chỉ nhắc lại, nếu chưa thì tự tranh cử.
func (n *BullyNode) challenge(from int) {
	if !n.StartElection() {
		if leader, alive, _ := n.state(); alive && leader == n.ID {
			_, _ = send(n.peers[from], Msg{Type: "COORDINATOR", From: n.ID})
		}
	}
}

// StartElection thực thi thuật toán Bully: hỏi mọi node có ID lớn hơn.
// Trả về false nếu không cần bầu (đã sập, đang bầu, hoặc chính mình đang là leader).
func (n *BullyNode) StartElection() bool {
	n.mu.Lock()
	if !n.alive || n.electing || n.leaderID == n.ID {
		n.mu.Unlock()
		return false
	}
	n.electing = true
	n.round++
	round := n.round
	n.mu.Unlock()

	var higher []string
	for id := n.ID + 1; id <= len(n.peers); id++ {
		higher = append(higher, fmt.Sprintf("P%d", id))
	}
	if len(higher) > 0 {
		fmt.Printf("[P%d] Send ELECTION -> %s\n", n.ID, strings.Join(higher, ", "))
	}
	gotOK := false
	for id := n.ID + 1; id <= len(n.peers); id++ {
		if resp, err := send(n.peers[id], Msg{Type: "ELECTION", From: n.ID}); err == nil && resp.Type == "OK" {
			gotOK = true
		}
	}

	if gotOK {
		// Nhường node lớn hơn, nhưng nếu node đó cũng sập trước khi công bố thì phải bầu lại
		time.AfterFunc(coordTimeout, func() {
			n.mu.Lock()
			expired := n.alive && n.electing && n.round == round
			if expired {
				n.electing = false
			}
			n.mu.Unlock()
			if expired {
				fmt.Printf("[P%d] No COORDINATOR received -> restarting election\n", n.ID)
				n.StartElection()
			}
		})
		return true
	}

	n.mu.Lock()
	if !n.alive || n.round != round {
		n.mu.Unlock()
		return true
	}
	n.leaderID, n.electing = n.ID, false
	n.round++
	n.mu.Unlock()
	fmt.Printf("[P%d] Timeout waiting for %s -> NEW LEADER!\n", n.ID, strings.Join(higher, ", "))

	var lower []string
	for id := 1; id < n.ID; id++ {
		lower = append(lower, fmt.Sprintf("P%d", id))
	}
	fmt.Printf("[P%d] Broadcast COORDINATOR victory to %s\n", n.ID, strings.Join(lower, ", "))
	for id := 1; id < n.ID; id++ {
		_, _ = send(n.peers[id], Msg{Type: "COORDINATOR", From: n.ID})
	}
	return true
}

type Cluster map[int]*BullyNode

func NewCluster(size int) (Cluster, error) {
	c, peers := Cluster{}, map[int]string{}
	for id := 1; id <= size; id++ {
		nd, err := NewBullyNode(id, size)
		if err != nil {
			return nil, err
		}
		c[id], peers[id] = nd, nd.ln.Addr().String()
	}
	for id, nd := range c {
		// Lệch pha heartbeat để P2 kiểm tra trước, cho trace giống kịch bản trong slide.
		// Node nào phát hiện trước thì kết quả bầu cử vẫn như nhau.
		first := 600 * time.Millisecond
		if id == 2 {
			first = 200 * time.Millisecond
		}
		nd.Start(peers, first, 300*time.Millisecond)
	}
	return c, nil
}

func (c Cluster) Close() {
	for _, nd := range c {
		nd.Crash()
	}
}

// WaitLeader chờ tới khi mọi node còn sống cùng công nhận want
func (c Cluster) WaitLeader(want int, timeout time.Duration) bool {
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		agreed := true
		for _, nd := range c {
			if leader, alive, electing := nd.state(); alive && (leader != want || electing) {
				agreed = false
			}
		}
		if agreed {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println("=== LAB 04: DISTRIBUTED LEADER ELECTION (BULLY ALGORITHM) ===")
	c, err := NewCluster(5)
	if err != nil {
		panic(err)
	}
	defer c.Close()
	fmt.Println("[SYSTEM] Spawned P1..P5 over TCP sockets. Initial Leader = P5.")

	c[5].Crash()
	fmt.Println("[SYSTEM] Active Leader P5 terminated.")
	if !c.WaitLeader(4, 5*time.Second) {
		panic("election did not converge")
	}
	fmt.Println("[SYSTEM] Election converged: P1..P4 now recognize P4 as Leader.")
}
