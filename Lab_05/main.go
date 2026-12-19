package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type TwoPCMsg struct {
	Type string `json:"type"` // VOTE_REQUEST, VOTE_COMMIT, VOTE_ABORT, GLOBAL_COMMIT, GLOBAL_ABORT, ACK, DECISION_REQ
	TxID int    `json:"tx_id"`
}

// appendWAL ghi đồng bộ (fsync) trạng thái xuống ổ đĩa trước khi gửi bản tin qua mạng
func appendWAL(path, entry string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	_, _ = f.WriteString(entry + "\n")
	_ = f.Sync()
}

func readWAL(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

type Coordinator struct {
	Addr         string
	WALPath      string
	Participants []string
	mu           sync.Mutex
	Decisions    map[int]string // TxID -> GLOBAL_COMMIT | GLOBAL_ABORT
	ln           net.Listener
}

func NewCoordinator(walDir string) *Coordinator {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	c := &Coordinator{
		Addr:      ln.Addr().String(),
		WALPath:   filepath.Join(walDir, "coordinator.wal"),
		Decisions: make(map[int]string),
		ln:        ln,
	}
	go c.serve()
	return c
}

func (c *Coordinator) Close() { _ = c.ln.Close() }

func (c *Coordinator) serve() {
	for {
		conn, err := c.ln.Accept()
		if err != nil {
			return
		}
		go func(cn net.Conn) {
			defer cn.Close()
			var req TwoPCMsg
			if json.NewDecoder(cn).Decode(&req) != nil {
				return
			}
			if req.Type == "DECISION_REQ" {
				c.mu.Lock()
				dec := c.Decisions[req.TxID]
				c.mu.Unlock()
				_ = json.NewEncoder(cn).Encode(TwoPCMsg{Type: dec, TxID: req.TxID})
			}
		}(conn)
	}
}

func rpc2PC(addr string, m TwoPCMsg) (TwoPCMsg, error) {
	conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err != nil {
		return TwoPCMsg{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(200 * time.Millisecond))
	if err := json.NewEncoder(conn).Encode(m); err != nil {
		return TwoPCMsg{}, err
	}
	var resp TwoPCMsg
	err = json.NewDecoder(conn).Decode(&resp)
	return resp, err
}

func (c *Coordinator) ExecuteTx(txID int) string {
	fmt.Printf("\n[COORD] Tx %d Started -> Log START_2PC\n", txID)
	appendWAL(c.WALPath, fmt.Sprintf("START_2PC %d", txID))

	// Pha 1: Gửi VOTE_REQUEST tới tất cả Participant
	fmt.Printf("[COORD] Multicast VOTE_REQUEST for Tx %d\n", txID)
	allCommit := true
	for _, pAddr := range c.Participants {
		resp, err := rpc2PC(pAddr, TwoPCMsg{Type: "VOTE_REQUEST", TxID: txID})
		if err != nil || resp.Type != "VOTE_COMMIT" {
			allCommit = false
		}
	}

	// Pha 2: Ghi quyết định bền vững xuống WAL rồi Multicast kết quả
	decision := "GLOBAL_ABORT"
	if allCommit {
		decision = "GLOBAL_COMMIT"
	}
	c.mu.Lock()
	c.Decisions[txID] = decision
	c.mu.Unlock()

	fmt.Printf("[COORD] Decision for Tx %d -> Log %s & Multicast\n", txID, decision)
	appendWAL(c.WALPath, fmt.Sprintf("%s %d", decision, txID))

	for _, pAddr := range c.Participants {
		_, _ = rpc2PC(pAddr, TwoPCMsg{Type: decision, TxID: txID})
	}
	return decision
}

type Participant struct {
	Name            string
	Addr            string
	CoordAddr       string
	WALPath         string
	FailAbortTx     int  // Giả lập xung đột khóa -> bỏ phiếu ABORT ở Tx này
	CrashAfterVote  int  // Giả lập sập nguồn ngay sau khi ghi VOTE_COMMIT ở Tx này
	mu              sync.Mutex
	State           map[int]string
	crashed         bool
	ln              net.Listener
}

func NewParticipant(name, walDir, coordAddr string) *Participant {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	p := &Participant{
		Name:      name,
		Addr:      ln.Addr().String(),
		CoordAddr: coordAddr,
		WALPath:   filepath.Join(walDir, name+".wal"),
		State:     make(map[int]string),
		ln:        ln,
	}
	go p.serve()
	return p
}

func (p *Participant) Close() { _ = p.ln.Close() }

func (p *Participant) serve() {
	for {
		conn, err := p.ln.Accept()
		if err != nil {
			return
		}
		go func(cn net.Conn) {
			defer cn.Close()
			p.mu.Lock()
			if p.crashed {
				p.mu.Unlock()
				return
			}
			p.mu.Unlock()

			var req TwoPCMsg
			if json.NewDecoder(cn).Decode(&req) != nil {
				return
			}
			switch req.Type {
			case "VOTE_REQUEST":
				if req.TxID == p.FailAbortTx {
					appendWAL(p.WALPath, fmt.Sprintf("VOTE_ABORT %d", req.TxID))
					p.mu.Lock()
					p.State[req.TxID] = "ABORTED"
					p.mu.Unlock()
					fmt.Printf("[%s] Lock Conflict! -> Log VOTE_ABORT -> Reply VOTE_ABORT\n", p.Name)
					_ = json.NewEncoder(cn).Encode(TwoPCMsg{Type: "VOTE_ABORT", TxID: req.TxID})
					return
				}
				appendWAL(p.WALPath, fmt.Sprintf("VOTE_COMMIT %d", req.TxID))
				p.mu.Lock()
				p.State[req.TxID] = "UNCERTAIN"
				if req.TxID == p.CrashAfterVote {
					p.crashed = true
				}
				p.mu.Unlock()
				fmt.Printf("[%s] Log VOTE_COMMIT -> Reply VOTE_COMMIT\n", p.Name)
				_ = json.NewEncoder(cn).Encode(TwoPCMsg{Type: "VOTE_COMMIT", TxID: req.TxID})
				if req.TxID == p.CrashAfterVote {
					fmt.Printf("[%s] *** CRASHED after voting YES for Tx %d ***\n", p.Name, req.TxID)
				}

			case "GLOBAL_COMMIT", "GLOBAL_ABORT":
				appendWAL(p.WALPath, fmt.Sprintf("%s %d", req.Type, req.TxID))
				p.mu.Lock()
				p.State[req.TxID] = req.Type
				p.mu.Unlock()
				action := "Commit"
				if req.Type == "GLOBAL_ABORT" {
					action = "Rollback"
				}
				fmt.Printf("[%s] Recv %s -> %s -> Reply ACK\n", p.Name, req.Type, action)
				_ = json.NewEncoder(cn).Encode(TwoPCMsg{Type: "ACK", TxID: req.TxID})
			}
		}(conn)
	}
}

// RebootAndRecover đọc lại file WAL sau khi khởi động lại, hỏi Coordinator các Tx đang UNCERTAIN
func (p *Participant) RebootAndRecover() {
	p.mu.Lock()
	p.crashed = false
	p.mu.Unlock()

	status := make(map[int]string)
	for _, line := range readWAL(p.WALPath) {
		var action string
		var tx int
		if _, err := fmt.Sscanf(line, "%s %d", &action, &tx); err == nil {
			status[tx] = action
		}
	}
	for tx, st := range status {
		if st == "VOTE_COMMIT" {
			fmt.Printf("[%s] REBOOT WAL Recovery: Tx %d is UNCERTAIN -> Querying Coordinator...\n", p.Name, tx)
			resp, err := rpc2PC(p.CoordAddr, TwoPCMsg{Type: "DECISION_REQ", TxID: tx})
			if err == nil && (resp.Type == "GLOBAL_COMMIT" || resp.Type == "GLOBAL_ABORT") {
				appendWAL(p.WALPath, fmt.Sprintf("%s %d", resp.Type, tx))
				p.mu.Lock()
				p.State[tx] = resp.Type
				p.mu.Unlock()
				fmt.Printf("[%s] Recovered Tx %d -> Applied %s from WAL + Coordinator\n", p.Name, tx, resp.Type)
			}
		}
	}
}

func run2PCDemo(walDir string) (string, string, string) {
	_ = os.MkdirAll(walDir, 0755)
	coord := NewCoordinator(walDir)
	defer coord.Close()

	p1 := NewParticipant("P1", walDir, coord.Addr)
	p2 := NewParticipant("P2", walDir, coord.Addr)
	p3 := NewParticipant("P3", walDir, coord.Addr)
	defer p1.Close()
	defer p2.Close()
	defer p3.Close()
	coord.Participants = []string{p1.Addr, p2.Addr, p3.Addr}

	// Kịch bản 1: Tx 101 - P3 bị xung đột khóa nên bỏ phiếu VOTE_ABORT
	p3.FailAbortTx = 101
	d101 := coord.ExecuteTx(101)
	fmt.Println("[SYSTEM] Tx 101 Aborted Cleanly.")

	// Kịch bản 2: Tx 102 - Cả 3 đều đồng thuận VOTE_COMMIT
	d102 := coord.ExecuteTx(102)
	fmt.Println("[SYSTEM] Tx 102 Committed Cleanly.")

	// Kịch bản 3: Tx 103 - P2 sập nguồn ngay sau khi bỏ phiếu YES, sau đó Reboot phục hồi từ WAL
	p2.CrashAfterVote = 103
	coord.ExecuteTx(103)
	p2.RebootAndRecover()
	p2.mu.Lock()
	p2Final := p2.State[103]
	p2.mu.Unlock()
	return d101, d102, p2Final
}

func main() {
	fmt.Println("=== LAB 05: TWO-PHASE COMMIT (2PC) SIMULATOR WITH WAL RECOVERY ===")
	tmpDir, _ := os.MkdirTemp("", "2pc-wal-*")
	defer os.RemoveAll(tmpDir)
	run2PCDemo(tmpDir)
}
