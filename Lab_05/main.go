package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const rpcTimeout = 300 * time.Millisecond

type TwoPCMsg struct {
	Type string `json:"type"` // VOTE_REQUEST, VOTE_COMMIT, VOTE_ABORT, GLOBAL_COMMIT, GLOBAL_ABORT, ACK, DECISION_REQ, UNKNOWN
	TxID int    `json:"tx_id"`
}

// ============================================================================
// 1. STABLE STORAGE: WRITE-AHEAD LOG
// ============================================================================

// appendWAL ghi đồng bộ (fsync) trạng thái xuống đĩa TRƯỚC khi gửi bản tin tương ứng.
// Không ghi được log thì không được đi tiếp, nên lỗi ở đây là lỗi chết.
func appendWAL(path, action string, txID int) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := fmt.Fprintf(f, "%s %d\n", action, txID); err != nil {
		panic(err)
	}
	if err := f.Sync(); err != nil {
		panic(err)
	}
}

// replayWAL đọc lại log, trả về bản ghi CUỐI CÙNG của từng giao dịch.
func replayWAL(path string) map[int]string {
	last := make(map[int]string)
	b, err := os.ReadFile(path)
	if err != nil {
		return last // chưa có log
	}
	for _, line := range strings.Split(string(b), "\n") {
		var action string
		var tx int
		if _, err := fmt.Sscanf(line, "%s %d", &action, &tx); err == nil {
			last[tx] = action
		}
	}
	return last
}

func rpc(addr string, m TwoPCMsg) (TwoPCMsg, error) {
	conn, err := net.DialTimeout("tcp", addr, rpcTimeout)
	if err != nil {
		return TwoPCMsg{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(rpcTimeout))
	if err := json.NewEncoder(conn).Encode(m); err != nil {
		return TwoPCMsg{}, err
	}
	var resp TwoPCMsg
	err = json.NewDecoder(conn).Decode(&resp)
	return resp, err
}

func serve(ln net.Listener, handle func(TwoPCMsg) (TwoPCMsg, bool)) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req TwoPCMsg
			if json.NewDecoder(c).Decode(&req) != nil {
				return
			}
			if resp, ok := handle(req); ok {
				_ = json.NewEncoder(c).Encode(resp)
			}
		}(conn)
	}
}

func listen() net.Listener {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	return ln
}

// ============================================================================
// 2. COORDINATOR: INIT -> WAIT -> GLOBAL_COMMIT | GLOBAL_ABORT -> END
// ============================================================================

type Coordinator struct {
	Addr         string
	WALPath      string
	Participants []string
	mu           sync.Mutex
	decisions    map[int]string
	ln           net.Listener
}

// NewCoordinator khởi động (hoặc khởi động lại) từ WAL.
// Giao dịch có START_2PC mà chưa có quyết định -> chưa ai được phép commit -> an toàn để GLOBAL_ABORT.
func NewCoordinator(walDir string) *Coordinator {
	ln := listen()
	c := &Coordinator{
		Addr:      ln.Addr().String(),
		WALPath:   filepath.Join(walDir, "coordinator.wal"),
		decisions: make(map[int]string),
		ln:        ln,
	}
	for tx, action := range replayWAL(c.WALPath) {
		if action == "START_2PC" {
			action = "GLOBAL_ABORT"
			appendWAL(c.WALPath, action, tx)
			fmt.Printf("[COORD] REBOOT: Tx %d has no decision in WAL -> GLOBAL_ABORT\n", tx)
		}
		if action == "GLOBAL_COMMIT" || action == "GLOBAL_ABORT" {
			c.decisions[tx] = action
		}
	}
	go serve(ln, c.handle)
	return c
}

func (c *Coordinator) Close() { _ = c.ln.Close() }

func (c *Coordinator) handle(req TwoPCMsg) (TwoPCMsg, bool) {
	if req.Type != "DECISION_REQ" {
		return TwoPCMsg{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if dec, ok := c.decisions[req.TxID]; ok {
		return TwoPCMsg{Type: dec, TxID: req.TxID}, true
	}
	return TwoPCMsg{Type: "UNKNOWN", TxID: req.TxID}, true // chưa quyết định -> participant phải chờ tiếp
}

func (c *Coordinator) ExecuteTx(txID int) string {
	fmt.Printf("\n[COORD] Tx %d Started -> Log START_2PC\n", txID)
	appendWAL(c.WALPath, "START_2PC", txID)

	// PHA 1 (VOTING): không trả lời kịp cũng tính là phiếu ABORT
	fmt.Println("[COORD] Multicast VOTE_REQUEST")
	decision, reason := "GLOBAL_COMMIT", "All votes are VOTE_COMMIT"
	for i, addr := range c.Participants {
		resp, err := rpc(addr, TwoPCMsg{Type: "VOTE_REQUEST", TxID: txID})
		switch {
		case err != nil:
			decision, reason = "GLOBAL_ABORT", fmt.Sprintf("Vote timeout from P%d", i+1)
		case resp.Type != "VOTE_COMMIT":
			decision, reason = "GLOBAL_ABORT", "Recv "+resp.Type
		}
	}

	// PHA 2 (DECISION): fsync quyết định TRƯỚC, sau đó mới cho bất kỳ ai nhìn thấy nó
	fmt.Printf("[COORD] %s -> Log %s\n", reason, decision)
	appendWAL(c.WALPath, decision, txID)
	c.mu.Lock()
	c.decisions[txID] = decision
	c.mu.Unlock()

	fmt.Printf("[COORD] Multicast %s\n", decision)
	acks := 0
	for _, addr := range c.Participants {
		if resp, err := rpc(addr, TwoPCMsg{Type: decision, TxID: txID}); err == nil && resp.Type == "ACK" {
			acks++
		}
	}
	fmt.Printf("[COORD] ACK received: %d/%d\n", acks, len(c.Participants))
	return decision
}

// ============================================================================
// 3. PARTICIPANT: INIT -> READY -> COMMITTED | ABORTED
// ============================================================================

// Chuyển bản ghi WAL thành trạng thái của máy trạng thái participant
var stateOf = map[string]string{
	"VOTE_COMMIT":   "READY", // uncertain: đã hứa commit, KHÔNG được tự quyết
	"VOTE_ABORT":    "ABORTED",
	"GLOBAL_ABORT":  "ABORTED",
	"GLOBAL_COMMIT": "COMMITTED",
}

type Participant struct {
	Name           string
	Addr           string
	WALPath        string
	LockConflictTx int // fault injection: bỏ phiếu ABORT ở Tx này
	CrashAfterVote int // fault injection: sập ngay sau khi trả VOTE_COMMIT ở Tx này
	mu             sync.Mutex
	state          map[int]string
	ln             net.Listener
}

// NewParticipant khởi động (hoặc khởi động lại): bộ nhớ RAM trống, trạng thái dựng lại hoàn toàn từ WAL.
func NewParticipant(name, walDir string) *Participant {
	ln := listen()
	p := &Participant{
		Name:    name,
		Addr:    ln.Addr().String(),
		WALPath: filepath.Join(walDir, name+".wal"),
		state:   make(map[int]string),
		ln:      ln,
	}
	for tx, action := range replayWAL(p.WALPath) {
		p.state[tx] = stateOf[action]
	}
	go serve(ln, p.handle)
	return p
}

func (p *Participant) Close() { _ = p.ln.Close() }

func (p *Participant) State(tx int) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state[tx]
}

func (p *Participant) transition(action string, tx int) {
	appendWAL(p.WALPath, action, tx)
	p.state[tx] = stateOf[action]
}

func (p *Participant) handle(req TwoPCMsg) (TwoPCMsg, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	reply := func(t string) (TwoPCMsg, bool) { return TwoPCMsg{Type: t, TxID: req.TxID}, true }

	switch req.Type {
	case "VOTE_REQUEST":
		if req.TxID == p.LockConflictTx {
			p.transition("VOTE_ABORT", req.TxID)
			fmt.Printf("[%s] Lock Conflict! -> Log VOTE_ABORT -> Reply VOTE_ABORT\n", p.Name)
			return reply("VOTE_ABORT")
		}
		p.transition("VOTE_COMMIT", req.TxID)
		fmt.Printf("[%s] Log VOTE_COMMIT -> Reply VOTE_COMMIT\n", p.Name)
		if req.TxID == p.CrashAfterVote {
			_ = p.ln.Close() // phiếu đang trên đường đi, tiến trình không nhận thêm gì nữa
			fmt.Printf("[%s] *** CRASHED after voting YES for Tx %d ***\n", p.Name, req.TxID)
		}
		return reply("VOTE_COMMIT")

	case "GLOBAL_COMMIT", "GLOBAL_ABORT":
		p.apply(req.Type, req.TxID)
		fmt.Println(" -> Reply ACK")
		return reply("ACK")
	}
	return TwoPCMsg{}, false
}

func (p *Participant) apply(decision string, tx int) {
	action := map[string]string{"GLOBAL_COMMIT": "Commit", "GLOBAL_ABORT": "Rollback"}[decision]
	if p.state[tx] != stateOf[decision] { // nhận trùng quyết định thì chỉ ACK lại (idempotent)
		p.transition(decision, tx)
	}
	fmt.Printf("[%s] Recv %s -> %s", p.Name, decision, action)
}

// Recover: với mỗi Tx còn READY sau khi đọc WAL, hỏi Coordinator quyết định cuối cùng.
// Trả về số Tx vẫn chưa giải quyết được (Coordinator không trả lời -> phải chờ: 2PC là giao thức blocking).
func (p *Participant) Recover(coordAddr string) (blocked int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for tx, st := range p.state {
		if st != "READY" {
			continue
		}
		fmt.Printf("[%s] REBOOT: WAL ends with VOTE_COMMIT %d (READY/uncertain) -> Send DECISION_REQ\n", p.Name, tx)
		resp, err := rpc(coordAddr, TwoPCMsg{Type: "DECISION_REQ", TxID: tx})
		if err != nil || (resp.Type != "GLOBAL_COMMIT" && resp.Type != "GLOBAL_ABORT") {
			fmt.Printf("[%s] No decision available for Tx %d -> still BLOCKED in READY\n", p.Name, tx)
			blocked++
			continue
		}
		p.apply(resp.Type, tx)
		fmt.Printf(" -> Tx %d recovered\n", tx)
	}
	return blocked
}

// ============================================================================
// 4. KỊCH BẢN
// ============================================================================

type Result struct{ Tx101, Tx102, Tx103, P2State string }

func runDemo(walDir string) Result {
	if err := os.MkdirAll(walDir, 0o755); err != nil {
		panic(err)
	}
	for _, name := range []string{"coordinator", "P1", "P2", "P3"} { // làm rỗng log của lần chạy trước
		if err := os.WriteFile(filepath.Join(walDir, name+".wal"), nil, 0o644); err != nil {
			panic(err)
		}
	}
	coord := NewCoordinator(walDir)
	defer coord.Close()
	p1, p2, p3 := NewParticipant("P1", walDir), NewParticipant("P2", walDir), NewParticipant("P3", walDir)
	defer p1.Close()
	defer p3.Close()
	coord.Participants = []string{p1.Addr, p2.Addr, p3.Addr}
	var r Result

	p3.LockConflictTx = 101
	r.Tx101 = coord.ExecuteTx(101)
	fmt.Println("[SYSTEM] Tx 101 Aborted Cleanly.")

	r.Tx102 = coord.ExecuteTx(102)
	fmt.Println("[SYSTEM] Tx 102 Committed Cleanly.")

	p2.CrashAfterVote = 103
	r.Tx103 = coord.ExecuteTx(103)
	fmt.Println("[SYSTEM] P2 missed the decision. Restarting P2 from its WAL file...")
	p2 = NewParticipant("P2", walDir) // tiến trình mới, chỉ còn file WAL
	defer p2.Close()
	p2.Recover(coord.Addr)
	r.P2State = p2.State(103)
	fmt.Printf("[SYSTEM] Tx 103 on P2 after recovery = %s\n", r.P2State)
	return r
}

func main() {
	walDir := flag.String("wal", filepath.Join("output", "wal"), "thư mục chứa file WAL")
	flag.Parse()
	fmt.Println("=== LAB 05: TWO-PHASE COMMIT (2PC) SIMULATOR WITH WAL RECOVERY ===")
	runDemo(*walDir)

	fmt.Printf("\n[WAL FILES] %s\n", *walDir)
	for _, name := range []string{"coordinator", "P1", "P2", "P3"} {
		b, _ := os.ReadFile(filepath.Join(*walDir, name+".wal"))
		fmt.Printf("  %-15s %s\n", name+".wal", strings.ReplaceAll(strings.TrimSpace(string(b)), "\n", " | "))
	}
}
