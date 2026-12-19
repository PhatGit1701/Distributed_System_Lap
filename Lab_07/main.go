package main

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

type Vec [3]int

func (v Vec) Covers(req Vec) bool {
	return v[0] >= req[0] && v[1] >= req[1] && v[2] >= req[2]
}

func maxVec(a, b Vec) Vec {
	var out Vec
	for i := 0; i < 3; i++ {
		if a[i] > b[i] {
			out[i] = a[i]
		} else {
			out[i] = b[i]
		}
	}
	return out
}

type WriteOp struct {
	Origin int    `json:"origin"`
	Seq    int    `json:"seq"`
	Key    string `json:"key"`
	Value  string `json:"value"`
}

type RPC struct {
	Type   string    `json:"type"` // WRITE, STATUS, FETCH_OPS, APPLY_OPS, READ
	Key    string    `json:"key"`
	Value  string    `json:"value"`
	Clock  Vec       `json:"clock"`
	Ops    []WriteOp `json:"ops"`
}

type Replica struct {
	ID    int
	Name  string
	Addr  string
	mu    sync.Mutex
	Clock Vec
	Data  map[string]string
	Log   []WriteOp
	seen  map[string]bool
	ln    net.Listener
}

func NewReplica(id int, name string) *Replica {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	r := &Replica{
		ID:   id,
		Name: name,
		Addr: ln.Addr().String(),
		Data: make(map[string]string),
		seen: make(map[string]bool),
		ln:   ln,
	}
	go r.serve()
	return r
}

func (r *Replica) Close() { _ = r.ln.Close() }

func opID(op WriteOp) string { return fmt.Sprintf("%d:%d", op.Origin, op.Seq) }

func (r *Replica) applyLocked(op WriteOp) {
	id := opID(op)
	if r.seen[id] {
		return
	}
	r.seen[id] = true
	r.Log = append(r.Log, op)
	r.Data[op.Key] = op.Value
	if op.Seq > r.Clock[op.Origin] {
		r.Clock[op.Origin] = op.Seq
	}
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
			if json.NewDecoder(c).Decode(&req) != nil {
				return
			}
			r.mu.Lock()
			defer r.mu.Unlock()

			switch req.Type {
			case "WRITE":
				seq := r.Clock[r.ID] + 1
				r.applyLocked(WriteOp{Origin: r.ID, Seq: seq, Key: req.Key, Value: req.Value})
				_ = json.NewEncoder(c).Encode(RPC{Clock: r.Clock})
			case "STATUS":
				_ = json.NewEncoder(c).Encode(RPC{Clock: r.Clock})
			case "FETCH_OPS":
				opsCopy := append([]WriteOp(nil), r.Log...)
				_ = json.NewEncoder(c).Encode(RPC{Ops: opsCopy, Clock: r.Clock})
			case "APPLY_OPS":
				for _, op := range req.Ops {
					r.applyLocked(op)
				}
				_ = json.NewEncoder(c).Encode(RPC{Clock: r.Clock})
			case "READ":
				_ = json.NewEncoder(c).Encode(RPC{Value: r.Data[req.Key], Clock: r.Clock})
			}
		}(conn)
	}
}

func callReplica(addr string, req RPC) RPC {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	_ = json.NewEncoder(conn).Encode(req)
	var resp RPC
	_ = json.NewDecoder(conn).Decode(&resp)
	return resp
}

// SessionProxy theo dõi V_read và V_write để đảm bảo Read-Your-Writes & Monotonic Reads
type SessionProxy struct {
	ClientName string
	VRead      Vec
	VWrite     Vec
	Replicas   []*Replica
}

func (p *SessionProxy) Write(target int, key, val string) {
	srv := p.Replicas[target]
	fmt.Printf("[%s] Write (%s='%s') -> Sent to Server %s\n", p.ClientName, key, val, srv.Name)
	resp := callReplica(srv.Addr, RPC{Type: "WRITE", Key: key, Value: val})
	p.VWrite = maxVec(p.VWrite, resp.Clock)
	fmt.Printf("[%s] Write ACK | %s V_write updated to %v\n", srv.Name, p.ClientName, p.VWrite)
}

func (p *SessionProxy) Read(target int, key string) string {
	srv := p.Replicas[target]
	required := maxVec(p.VWrite, p.VRead) // Hợp cả RYW (V_write) và MR (V_read)
	st := callReplica(srv.Addr, RPC{Type: "STATUS"})
	fmt.Printf("[SYSTEM] Routing %s Read('%s') to %s... %s Clock = %v\n",
		p.ClientName, key, srv.Name, srv.Name, st.Clock)

	if !st.Clock.Covers(required) {
		fmt.Printf("[PROXY] Validation Failed! %s Clock %v < Required %v\n", srv.Name, st.Clock, required)
		for i, peer := range p.Replicas {
			if st.Clock[i] < required[i] {
				fmt.Printf("[PROXY] Fetching missing Write Set from %s -> Applying to %s...\n", peer.Name, srv.Name)
				fetched := callReplica(peer.Addr, RPC{Type: "FETCH_OPS"})
				callReplica(srv.Addr, RPC{Type: "APPLY_OPS", Ops: fetched.Ops})
			}
		}
	}

	res := callReplica(srv.Addr, RPC{Type: "READ", Key: key})
	p.VRead = maxVec(p.VRead, res.Clock)
	fmt.Printf("[%s] Clock = %v | Read('%s') -> Returns '%s'\n", srv.Name, res.Clock, key, res.Value)
	return res.Value
}

func runSessionDemo() (string, string) {
	s1 := NewReplica(0, "S1")
	s2 := NewReplica(1, "S2")
	s3 := NewReplica(2, "S3")
	defer s1.Close()
	defer s2.Close()
	defer s3.Close()
	reps := []*Replica{s1, s2, s3}

	clientA := &SessionProxy{ClientName: "CLIENT_A", Replicas: reps}
	clientB := &SessionProxy{ClientName: "CLIENT_B", Replicas: reps}

	// 1. Kiểm chứng Read-Your-Writes (RYW)
	fmt.Println("\n--- 1. KIỂM CHỨNG READ-YOUR-WRITES ---")
	clientA.Write(0, "profile", "Alice")     // Ghi ở S1 -> V_write = [1,0,0]
	gotRYW := clientA.Read(1, "profile")     // Đọc ở S2 đang rỗng [0,0,0] -> Proxy tự bù dữ liệu
	fmt.Println("[CLIENT_A] Read-Your-Writes Guarantee Preserved!")

	// 2. Kiểm chứng Monotonic Reads (MR)
	fmt.Println("\n--- 2. KIỂM CHỨNG MONOTONIC READS ---")
	clientB.Write(1, "profile", "Bob")       // Client B cập nhật ở S2 -> S2 Clock = [1,1,0]
	_ = clientA.Read(1, "profile")           // Client A đọc thấy 'Bob' ở S2 -> V_read = [1,1,0]
	gotMR := clientA.Read(2, "profile")      // Client A chuyển sang S3 đang cũ [0,0,0] -> Proxy kéo đủ S1 & S2
	fmt.Println("[CLIENT_A] Monotonic Reads Guarantee Preserved!")

	return gotRYW, gotMR
}

func main() {
	fmt.Println("=== LAB 07: CLIENT-CENTRIC CONSISTENCY SESSION PROXY ===")
	runSessionDemo()
}
