package main

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"sync"
	"time"
)

// M = 8 bit -> Vòng Chord 0..255 (dùng byte đầu của SHA-1 để dễ theo dõi trên console)
const (
	M          = 8
	RingSize   = 1 << M // 256
	SuccCount  = 2      // độ dài successor list: 1 bản chính + 2 bản sao
	rpcTimeout = 300 * time.Millisecond
)

func hashID(text string) int {
	sum := sha1.Sum([]byte(text))
	return int(sum[0])
}

// inInterval kiểm tra id thuộc (start, end) hoặc (start, end] trên vòng tròn mod 256
func inInterval(id, start, end int, inclusiveEnd bool) bool {
	if inclusiveEnd && id == end {
		return true
	}
	if start < end {
		return id > start && id < end
	}
	return id > start || id < end // vòng qua mốc 0 (wrap-around)
}

// ============================================================================
// 1. RPC STUB: marshaling / unmarshaling
//    Khung truyền: [4 byte độ dài big-endian][JSON của Request hoặc Response]
// ============================================================================

type Request struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Trace  bool            `json:"trace"` // bật log 2 đầu stub để quan sát lời gọi end-to-end
}

type Response struct {
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

func writeFrame(w io.Writer, v any) (int, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return 0, err
	}
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(body)))
	return w.Write(append(frame, body...))
}

func readFrame(r io.Reader, v any) error {
	var head [4]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return err
	}
	size := binary.BigEndian.Uint32(head[:])
	if size > 1<<20 {
		return errors.New("frame too large")
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(r, body); err != nil {
		return err
	}
	return json.Unmarshal(body, v)
}

// Call là client stub: đóng gói tham số -> gửi qua TCP -> chờ và mở gói kết quả.
func Call(addr, method string, params, result any, trace bool) error {
	conn, err := net.DialTimeout("tcp", addr, rpcTimeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second)) // lookup đệ quy có thể phải chờ vài node đã sập

	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	if trace {
		fmt.Printf("    [CLIENT STUB] marshal   %s%s -> gửi tới %s\n", method, raw, addr)
	}
	if _, err := writeFrame(conn, Request{Method: method, Params: raw, Trace: trace}); err != nil {
		return err
	}
	var resp Response
	if err := readFrame(conn, &resp); err != nil {
		return err
	}
	if resp.Error != "" {
		return errors.New(resp.Error)
	}
	if trace {
		fmt.Printf("    [CLIENT STUB] unmarshal kết quả %s\n", resp.Result)
	}
	return json.Unmarshal(resp.Result, result)
}

type Handler func(params json.RawMessage) (any, error)

// Serve là server stub (skeleton): mở gói request, gọi đúng thủ tục cục bộ, đóng gói kết quả trả về.
func Serve(ln net.Listener, name string, handlers map[string]Handler) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req Request
			if readFrame(c, &req) != nil {
				return
			}
			if req.Trace {
				fmt.Printf("    [SERVER STUB] %s unmarshal %s%s -> gọi thủ tục cục bộ\n", name, req.Method, req.Params)
			}
			h, ok := handlers[req.Method]
			if !ok {
				_, _ = writeFrame(c, Response{Error: "unknown method " + req.Method})
				return
			}
			out, err := h(req.Params)
			if err != nil {
				_, _ = writeFrame(c, Response{Error: err.Error()})
				return
			}
			raw, _ := json.Marshal(out)
			_, _ = writeFrame(c, Response{Result: raw})
		}(conn)
	}
}

// ============================================================================
// 2. CHORD NODE
// ============================================================================

type NodeInfo struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
	Addr string `json:"addr"`
}

func (n NodeInfo) String() string { return fmt.Sprintf("%s(%d)", n.Name, n.ID) }

// Record: Version tăng mỗi lần đăng ký lại để bản cũ không ghi đè bản mới
type Record struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Version int    `json:"version"`
}

type LookupArgs struct {
	Target int      `json:"target"`
	Hops   []string `json:"hops,omitempty"`
}

type LookupReply struct {
	Node NodeInfo `json:"node"`
	Done bool     `json:"done"` // true: Node là successor; false: Node là hop kế tiếp
	Hops []string `json:"hops,omitempty"`
}

type ChordNode struct {
	Info       NodeInfo
	Fingers    [M]NodeInfo // Finger[i] = successor((ID + 2^i) mod 256)
	Successors []NodeInfo  // các node kế tiếp trên vòng: định tuyến dự phòng + nơi giữ bản sao
	mu         sync.Mutex
	store      map[string]Record
	ln         net.Listener
}

func NewChordNode(name string) (*ChordNode, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	return &ChordNode{
		Info:  NodeInfo{Name: name, ID: hashID(name), Addr: ln.Addr().String()},
		store: make(map[string]Record),
		ln:    ln,
	}, nil
}

func (n *ChordNode) Close() { _ = n.ln.Close() }

func alive(node NodeInfo) bool {
	var ok bool
	return Call(node.Addr, "Ping", struct{}{}, &ok, false) == nil
}

// step là 1 bước định tuyến Chord, bỏ qua các node đã sập:
//   - target thuộc (n, successor] -> tìm xong
//   - ngược lại nhảy tới finger xa nhất còn sống nằm trong (n, target)
func (n *ChordNode) step(target int) (next NodeInfo, done bool, err error) {
	var succ *NodeInfo
	for i := range n.Successors {
		if alive(n.Successors[i]) {
			succ = &n.Successors[i]
			break
		}
	}
	if succ == nil {
		return NodeInfo{}, false, errors.New("không còn successor nào sống")
	}
	if inInterval(target, n.Info.ID, succ.ID, true) {
		return *succ, true, nil
	}
	for i := M - 1; i >= 0; i-- {
		f := n.Fingers[i]
		if inInterval(f.ID, n.Info.ID, target, false) && alive(f) {
			return f, false, nil
		}
	}
	return *succ, false, nil
}

func (n *ChordNode) putLocal(r Record) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if r.Version > n.store[r.Key].Version {
		n.store[r.Key] = r
	}
}

func (n *ChordNode) handlers() map[string]Handler {
	return map[string]Handler{
		"Ping": func(json.RawMessage) (any, error) { return true, nil },

		// Iterative: chỉ trả về hop kế tiếp, client tự đi tiếp
		"NextHop": func(p json.RawMessage) (any, error) {
			var a LookupArgs
			if err := json.Unmarshal(p, &a); err != nil {
				return nil, err
			}
			next, done, err := n.step(a.Target)
			return LookupReply{Node: next, Done: done}, err
		},

		// Recursive: node tự gọi tiếp node sau rồi trả kết quả ngược về
		"FindSuccessor": func(p json.RawMessage) (any, error) {
			var a LookupArgs
			if err := json.Unmarshal(p, &a); err != nil {
				return nil, err
			}
			a.Hops = append(a.Hops, n.Info.String())
			next, done, err := n.step(a.Target)
			if err != nil {
				return nil, err
			}
			if done {
				return LookupReply{Node: next, Done: true, Hops: append(a.Hops, next.String())}, nil
			}
			var out LookupReply
			err = Call(next.Addr, "FindSuccessor", a, &out, false)
			return out, err
		},

		// Put chạy ở node chủ của khóa: lưu cục bộ rồi nhân bản sang successor list
		"Put": func(p json.RawMessage) (any, error) {
			var r Record
			if err := json.Unmarshal(p, &r); err != nil {
				return nil, err
			}
			n.mu.Lock()
			r.Version = n.store[r.Key].Version + 1
			n.store[r.Key] = r
			n.mu.Unlock()
			copies := []string{n.Info.String()}
			for _, s := range n.Successors {
				var ok bool
				if Call(s.Addr, "Replicate", r, &ok, false) == nil {
					copies = append(copies, s.String())
				}
			}
			return copies, nil
		},
		"Replicate": func(p json.RawMessage) (any, error) {
			var r Record
			if err := json.Unmarshal(p, &r); err != nil {
				return nil, err
			}
			n.putLocal(r)
			return true, nil
		},
		"Get": func(p json.RawMessage) (any, error) {
			var key string
			if err := json.Unmarshal(p, &key); err != nil {
				return nil, err
			}
			n.mu.Lock()
			defer n.mu.Unlock()
			r, ok := n.store[key]
			if !ok {
				return nil, fmt.Errorf("không có bản ghi %q", key)
			}
			return r, nil
		},
	}
}

// NewRing tạo các node, tính Finger Table + successor list rồi mới mở phục vụ RPC
func NewRing(names []string) ([]*ChordNode, error) {
	var nodes []*ChordNode
	for _, name := range names {
		nd, err := NewChordNode(name)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, nd)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Info.ID < nodes[j].Info.ID })
	for i := 1; i < len(nodes); i++ {
		if nodes[i].Info.ID == nodes[i-1].Info.ID {
			return nil, fmt.Errorf("trùng ID %v và %v", nodes[i-1].Info, nodes[i].Info)
		}
	}
	successorOf := func(id int) NodeInfo {
		for _, nd := range nodes {
			if nd.Info.ID >= id {
				return nd.Info
			}
		}
		return nodes[0].Info
	}
	for i, nd := range nodes {
		for k := 0; k < M; k++ {
			nd.Fingers[k] = successorOf((nd.Info.ID + 1<<k) % RingSize)
		}
		for k := 1; k <= SuccCount && k < len(nodes); k++ {
			nd.Successors = append(nd.Successors, nodes[(i+k)%len(nodes)].Info)
		}
	}
	for _, nd := range nodes {
		go Serve(nd.ln, nd.Info.Name, nd.handlers())
	}
	return nodes, nil
}

// ============================================================================
// 3. CLIENT: đăng ký / tra cứu tên và gửi message theo tên
// ============================================================================

func lookupRecursive(entry, key string) (LookupReply, error) {
	var out LookupReply
	err := Call(entry, "FindSuccessor", LookupArgs{Target: hashID(key)}, &out, false)
	return out, err
}

func lookupIterative(entry NodeInfo, key string) (LookupReply, error) {
	cur, hops := entry, []string{entry.String()}
	for i := 0; i < RingSize; i++ {
		var out LookupReply
		if err := Call(cur.Addr, "NextHop", LookupArgs{Target: hashID(key)}, &out, false); err != nil {
			return out, err
		}
		fmt.Printf("    client -> %-12s trả lời: %s %s\n", cur, map[bool]string{true: "successor là", false: "hãy hỏi tiếp"}[out.Done], out.Node)
		hops = append(hops, out.Node.String())
		if out.Done {
			out.Hops = hops
			return out, nil
		}
		cur = out.Node
	}
	return LookupReply{}, errors.New("định tuyến không hội tụ")
}

func RegisterService(entry *ChordNode, name, endpoint string) (NodeInfo, []string, error) {
	lk, err := lookupRecursive(entry.Info.Addr, name)
	if err != nil {
		return NodeInfo{}, nil, err
	}
	var copies []string
	err = Call(lk.Node.Addr, "Put", Record{Key: name, Value: endpoint}, &copies, false)
	return lk.Node, copies, err
}

func LookupService(entry *ChordNode, name string, trace bool) (string, LookupReply, error) {
	lk, err := lookupRecursive(entry.Info.Addr, name)
	if err != nil {
		return "", lk, err
	}
	var r Record
	err = Call(lk.Node.Addr, "Get", name, &r, trace)
	return r.Value, lk, err
}

// MessagePeer là tiến trình nhận message, được định danh bằng tên logic thay vì IP
type MessagePeer struct {
	Name string
	ln   net.Listener
}

func NewMessagePeer(name, ip string) (*MessagePeer, error) {
	ln, err := net.Listen("tcp", net.JoinHostPort(ip, "0"))
	if err != nil {
		return nil, err
	}
	p := &MessagePeer{Name: name, ln: ln}
	go Serve(ln, name, map[string]Handler{
		"Deliver": func(raw json.RawMessage) (any, error) {
			var text string
			if err := json.Unmarshal(raw, &text); err != nil {
				return nil, err
			}
			return fmt.Sprintf("%s đã nhận: %s", name, text), nil
		},
	})
	return p, nil
}

func (p *MessagePeer) Addr() string { return p.ln.Addr().String() }
func (p *MessagePeer) Close()       { _ = p.ln.Close() }

// SendByName: tra tên -> địa chỉ hiện tại -> gọi RPC Deliver
func SendByName(entry *ChordNode, name, text string, trace bool) (string, error) {
	addr, _, err := LookupService(entry, name, false)
	if err != nil {
		return "", err
	}
	var ack string
	err = Call(addr, "Deliver", text, &ack, trace)
	return ack, err
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	fmt.Println("=== LAB 02: MINI-DHT REGISTRY + RPC STUB + MESSAGING CLIENT ===")
	nodes := must(NewRing([]string{"Node-A", "Node-B", "Node-C", "Node-D", "Node-E", "Node-F", "Node-G", "Node-H"}))
	byName := map[string]*ChordNode{}
	fmt.Println("\n[RING TOPOLOGY]")
	for _, nd := range nodes {
		defer nd.Close()
		byName[nd.Info.Name] = nd
		fmt.Printf("  %-12s TCP=%s | successors=%v\n", nd.Info, nd.Info.Addr, nd.Successors)
	}
	entry := nodes[0]

	const service = "chat-bob"
	bob := must(NewMessagePeer(service, "127.0.0.1"))
	fmt.Printf("\n[1] REGISTER '%s' (keyID=%d) -> %s\n", service, hashID(service), bob.Addr())
	owner, copies, err := RegisterService(entry, service, bob.Addr())
	if err != nil {
		panic(err)
	}
	fmt.Printf("  Node chủ = %s | các bản sao = %v\n", owner, copies)

	fmt.Printf("\n[2] ITERATIVE LOOKUP từ %s (client tự hỏi từng node)\n", entry.Info)
	it := must(lookupIterative(entry.Info, service))
	fmt.Printf("  Đường đi: %v\n", it.Hops)

	fmt.Printf("\n[3] RECURSIVE LOOKUP từ %s (node tự chuyển tiếp) + trace RPC Get\n", entry.Info)
	addr, rec, err := LookupService(entry, service, true)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  Đường đi: %v | endpoint = %s\n", rec.Hops, addr)

	fmt.Println("\n[4] GỬI MESSAGE THEO TÊN (trace RPC end-to-end)")
	fmt.Println("  ACK:", must(SendByName(entry, service, "Xin chao Bob", true)))

	fmt.Println("\n[5] BOB ĐỔI ĐỊA CHỈ IP -> đăng ký lại, client vẫn dùng tên cũ")
	bob.Close()
	bob2, err := NewMessagePeer(service, "127.0.0.2")
	if err != nil { // vài hệ điều hành chỉ mở sẵn 127.0.0.1 -> chỉ đổi port
		bob2 = must(NewMessagePeer(service, "127.0.0.1"))
	}
	defer bob2.Close()
	if _, _, err := RegisterService(entry, service, bob2.Addr()); err != nil {
		panic(err)
	}
	fmt.Printf("  Địa chỉ cũ %s -> địa chỉ mới %s\n", addr, bob2.Addr())
	fmt.Println("  ACK:", must(SendByName(entry, service, "Ban van o do chu?", false)))

	fmt.Printf("\n[6] CHỊU LỖI: node chủ %s sập\n", owner)
	byName[owner.Name].Close()
	if owner.Name == entry.Info.Name {
		entry = nodes[1]
	}
	addr2, rec2, err := LookupService(entry, service, false)
	if err != nil {
		panic(err)
	}
	fmt.Printf("  Đường đi mới: %v | %s trả bản sao: %s\n", rec2.Hops, rec2.Node, addr2)
	fmt.Println("  ACK:", must(SendByName(entry, service, "DHT van song", false)))
}
