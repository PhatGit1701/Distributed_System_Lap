package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	netDelay  = 20 * time.Millisecond  // độ trễ mạng giả lập cho mỗi RPC
	pollEvery = 50 * time.Millisecond  // chu kỳ kiểm tra lại khi proxy phải stall
	maxStall  = 2 * time.Second        // quá thời gian này thì từ chối đọc thay vì trả dữ liệu cũ
	rpcLimit  = 300 * time.Millisecond // timeout mỗi RPC
)

var ErrStale = errors.New("replica is stale and the missing write set is unavailable")

// Vec[i] = số thao tác ghi khởi phát tại replica i đã được áp dụng
type Vec [3]int

func (v Vec) String() string { return fmt.Sprintf("(%d, %d, %d)", v[0], v[1], v[2]) }

func (v Vec) Covers(req Vec) bool {
	return v[0] >= req[0] && v[1] >= req[1] && v[2] >= req[2]
}

func maxVec(a, b Vec) Vec {
	for i := range a {
		a[i] = max(a[i], b[i])
	}
	return a
}

type WriteOp struct {
	Origin  int    `json:"origin"`  // replica nhận lệnh ghi đầu tiên
	Seq     int    `json:"seq"`     // số thứ tự tại replica đó
	Lamport int    `json:"lamport"` // để mọi replica chọn cùng một bản thắng khi ghi đồng thời
	Key     string `json:"key"`
	Value   string `json:"value"`
}

type RPC struct {
	Type    string    `json:"type"` // WRITE, STATUS, FETCH_OPS, APPLY_OPS, READ
	Key     string    `json:"key"`
	Value   string    `json:"value"`
	Clock   Vec       `json:"clock"`
	Lamport int       `json:"lamport"`
	Ops     []WriteOp `json:"ops"`
}

// ============================================================================
// 1. REPLICA
// ============================================================================

type Replica struct {
	ID      int
	Name    string
	Addr    string
	ln      net.Listener
	mu      sync.Mutex
	clock   Vec
	lamport int
	data    map[string]WriteOp // key -> thao tác ghi đang thắng
	log     []WriteOp          // write set theo đúng thứ tự áp dụng
}

func NewReplica(id int) (*Replica, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	r := &Replica{ID: id, Name: fmt.Sprintf("S%d", id+1), Addr: ln.Addr().String(), ln: ln, data: map[string]WriteOp{}}
	go r.serve()
	return r, nil
}

func (r *Replica) Close() { _ = r.ln.Close() }

// apply chỉ nhận thao tác kế tiếp đúng thứ tự của từng origin, nên clock không bao giờ
// "khoe" một thao tác mà replica thật ra chưa có.
func (r *Replica) apply(op WriteOp) {
	if op.Seq != r.clock[op.Origin]+1 {
		return // đã có rồi, hoặc còn thiếu thao tác trước nó
	}
	r.clock[op.Origin] = op.Seq
	r.lamport = max(r.lamport, op.Lamport)
	r.log = append(r.log, op)
	cur, ok := r.data[op.Key]
	if !ok || op.Lamport > cur.Lamport || (op.Lamport == cur.Lamport && op.Origin > cur.Origin) {
		r.data[op.Key] = op
	}
}

func (r *Replica) handle(req RPC) RPC {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch req.Type {
	case "WRITE":
		r.lamport = max(r.lamport, req.Lamport)
		r.apply(WriteOp{Origin: r.ID, Seq: r.clock[r.ID] + 1, Lamport: r.lamport + 1, Key: req.Key, Value: req.Value})
	case "READ":
		return RPC{Value: r.data[req.Key].Value, Clock: r.clock, Lamport: r.lamport}
	case "FETCH_OPS": // chỉ trả về write set mà bên hỏi còn thiếu (req.Clock)
		var missing []WriteOp
		for _, op := range r.log {
			if op.Seq > req.Clock[op.Origin] {
				missing = append(missing, op)
			}
		}
		return RPC{Ops: missing, Clock: r.clock}
	case "APPLY_OPS":
		for _, op := range req.Ops {
			r.apply(op)
		}
	}
	return RPC{Clock: r.clock, Lamport: r.lamport}
}

func (r *Replica) serve() {
	for {
		conn, err := r.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req RPC
			if json.NewDecoder(c).Decode(&req) == nil {
				_ = json.NewEncoder(c).Encode(r.handle(req))
			}
		}(conn)
	}
}

func call(addr string, req RPC) (RPC, error) {
	time.Sleep(netDelay)
	conn, err := net.DialTimeout("tcp", addr, rpcLimit)
	if err != nil {
		return RPC{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(rpcLimit))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return RPC{}, err
	}
	var resp RPC
	err = json.NewDecoder(conn).Decode(&resp)
	return resp, err
}

// propagate chép write set còn thiếu từ src sang dst, trả về các thao tác đã chuyển
func propagate(src, dst string) ([]WriteOp, error) {
	st, err := call(dst, RPC{Type: "STATUS"})
	if err != nil {
		return nil, err
	}
	got, err := call(src, RPC{Type: "FETCH_OPS", Clock: st.Clock})
	if err != nil || len(got.Ops) == 0 {
		return nil, err
	}
	_, err = call(dst, RPC{Type: "APPLY_OPS", Ops: got.Ops})
	return got.Ops, err
}

// ============================================================================
// 2. SESSION PROXY: V_write -> Read-Your-Writes, V_read -> Monotonic Reads
// ============================================================================

type SessionProxy struct {
	Client   string
	VRead    Vec
	VWrite   Vec
	lamport  int
	replicas []*Replica
}

func (p *SessionProxy) Write(target int, key, val string) error {
	srv := p.replicas[target]
	fmt.Printf("[%s] Write (%s = '%s') -> Sent to Server %s\n", p.Client, key, val, srv.Name)
	resp, err := call(srv.Addr, RPC{Type: "WRITE", Key: key, Value: val, Lamport: p.lamport})
	if err != nil {
		return err
	}
	// Chỉ thành phần của replica nhận ghi là thao tác của chính client này
	p.VWrite[target] = max(p.VWrite[target], resp.Clock[target])
	p.lamport = max(p.lamport, resp.Lamport)
	fmt.Printf("[%s] Write ACK | %s V_write updated to %s\n", srv.Name, p.Client, p.VWrite)
	return nil
}

func (p *SessionProxy) Read(target int, key string) (string, error) {
	srv := p.replicas[target]
	st, err := call(srv.Addr, RPC{Type: "STATUS"})
	if err != nil {
		return "", err
	}
	fmt.Printf("[SYSTEM] Routing %s Read(%s) to Server %s... %s Clock = %s\n", p.Client, key, srv.Name, srv.Name, st.Clock)

	if !st.Clock.Covers(p.VWrite) {
		fmt.Printf("[PROXY] Read-Your-Writes Validation Failed! %s Clock %s < V_write %s\n", srv.Name, st.Clock, p.VWrite)
	}
	if !st.Clock.Covers(p.VRead) {
		fmt.Printf("[PROXY] Monotonic Reads Validation Failed! %s Clock %s < V_read %s\n", srv.Name, st.Clock, p.VRead)
	}
	if need := maxVec(p.VWrite, p.VRead); !st.Clock.Covers(need) {
		if err := p.catchUp(target, need); err != nil {
			return "", err
		}
	}

	res, err := call(srv.Addr, RPC{Type: "READ", Key: key})
	if err != nil {
		return "", err
	}
	p.VRead = maxVec(p.VRead, res.Clock)
	p.lamport = max(p.lamport, res.Lamport)
	fmt.Printf("[%s] Clock = %s | Read(%s) Executed -> Returns '%s' | V_read = %s\n", srv.Name, res.Clock, key, res.Value, p.VRead)
	return res.Value, nil
}

// catchUp giữ (stall) lệnh đọc tới khi replica đích đủ mới: kéo write set còn thiếu từ các replica khác,
// nếu chưa nơi nào có thì chờ rồi thử lại, quá maxStall thì báo lỗi.
func (p *SessionProxy) catchUp(target int, need Vec) error {
	dst := p.replicas[target]
	stalled := false
	for deadline := time.Now().Add(maxStall); time.Now().Before(deadline); time.Sleep(pollEvery) {
		for _, src := range p.replicas {
			if src == dst {
				continue
			}
			ops, err := propagate(src.Addr, dst.Addr)
			if err == nil && len(ops) > 0 {
				fmt.Printf("[PROXY] Fetching missing Write Set from %s -> Applying to %s:", src.Name, dst.Name)
				for _, op := range ops {
					fmt.Printf(" W%d@S%d(%s='%s')", op.Seq, op.Origin+1, op.Key, op.Value)
				}
				fmt.Println()
			}
			if st, err := call(dst.Addr, RPC{Type: "STATUS"}); err == nil && st.Clock.Covers(need) {
				fmt.Printf("[%s] State Updated to %s\n", dst.Name, st.Clock)
				return nil
			}
		}
		if !stalled {
			stalled = true
			fmt.Printf("[PROXY] Stalling read: no replica can bring %s up to %s yet, retrying every %v...\n", dst.Name, need, pollEvery)
		}
	}
	return ErrStale
}

func newReplicas() ([]*Replica, error) {
	var out []*Replica
	for i := 0; i < 3; i++ {
		r, err := NewReplica(i)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	fmt.Println("=== LAB 07: CLIENT-CENTRIC CONSISTENCY SESSION PROXY ===")
	reps, err := newReplicas()
	check(err)
	for _, r := range reps {
		defer r.Close()
	}
	alice := &SessionProxy{Client: "CLIENT_A", replicas: reps}
	bob := &SessionProxy{Client: "CLIENT_B", replicas: reps}
	const key = "Profile Name"

	fmt.Println("\n--- 1. READ-YOUR-WRITES ---")
	check(alice.Write(0, key, "Alice"))
	raw, err := call(reps[1].Addr, RPC{Type: "READ", Key: key})
	check(err)
	fmt.Printf("[NO PROXY] Đọc thẳng S2 lúc này -> '%s' (mất thao tác ghi của chính mình)\n", raw.Value)
	_, err = alice.Read(1, key)
	check(err)
	fmt.Println("[CLIENT_A] Read-Your-Writes Guarantee Preserved!")

	fmt.Println("\n--- 2. MONOTONIC READS ---")
	check(bob.Write(1, key, "Alice Nguyen"))
	_, err = alice.Read(1, key)
	check(err)
	raw, err = call(reps[2].Addr, RPC{Type: "READ", Key: key})
	check(err)
	fmt.Printf("[NO PROXY] Đọc thẳng S3 lúc này -> '%s' (lùi về quá khứ)\n", raw.Value)
	_, err = alice.Read(2, key)
	check(err)
	fmt.Println("[CLIENT_A] Monotonic Reads Guarantee Preserved!")

	fmt.Println("\n--- 3. STALL: replica nguồn S1 sập đúng lúc chỉ mình nó có dữ liệu mới ---")
	check(alice.Write(0, key, "Alice v3"))
	reps[0].Close()
	if _, err := alice.Read(1, key); err != nil {
		fmt.Printf("[PROXY] Read rejected after %v: %v\n", maxStall, err)
	}
}
