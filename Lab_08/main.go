package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math/rand"
	"net"
	"strings"
	"sync"
	"time"
)

const rpcTimeout = 300 * time.Millisecond

var (
	ErrNoQuorum = errors.New("quorum not reached")
	ErrNotFound = errors.New("key not found")
)

// Cấu trúc bộ nhớ theo slide: key -> {value, version_number, is_tombstone}
type Entry struct {
	Value       string `json:"value"`
	Version     int    `json:"version_number"`
	IsTombstone bool   `json:"is_tombstone"`
}

// newerThan là luật chọn bản thắng duy nhất, dùng chung cho đọc, ghi và gossip.
// Cùng version (hai client ghi đồng thời) thì tombstone thắng, rồi tới giá trị lớn hơn:
// quy ước tùy ý nhưng mọi node chọn như nhau nên vẫn hội tụ.
func (e Entry) newerThan(o Entry) bool {
	if e.Version != o.Version {
		return e.Version > o.Version
	}
	if e.IsTombstone != o.IsTombstone {
		return e.IsTombstone
	}
	return e.Value > o.Value
}

func (e Entry) String() string {
	if e.IsTombstone {
		return fmt.Sprintf("TOMBSTONE (Ver %d)", e.Version)
	}
	return fmt.Sprintf("val='%s' (Ver %d)", e.Value, e.Version)
}

type RPC struct {
	Type  string           `json:"type"` // GET, PUT, GOSSIP_SYNC
	Key   string           `json:"key"`
	Entry Entry            `json:"entry"`
	Store map[string]Entry `json:"store"`
}

// ============================================================================
// 1. REPLICA SERVER + PUSH-PULL ANTI-ENTROPY
// ============================================================================

type Node struct {
	Name  string
	Addr  string
	ln    net.Listener
	peers []*Node // chỉ dùng Name và Addr, mọi trao đổi đều qua socket
	stop  chan struct{}
	once  sync.Once
	mu    sync.Mutex
	store map[string]Entry
}

func NewNode(name string) (*Node, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	n := &Node{Name: name, Addr: ln.Addr().String(), ln: ln, stop: make(chan struct{}), store: map[string]Entry{}}
	go n.serve()
	return n, nil
}

func (n *Node) Close() { n.once.Do(func() { close(n.stop); _ = n.ln.Close() }) }

func (n *Node) snapshot() map[string]Entry {
	n.mu.Lock()
	defer n.mu.Unlock()
	cp := make(map[string]Entry, len(n.store))
	for k, v := range n.store {
		cp[k] = v
	}
	return cp
}

// merge giữ bản mới hơn của từng key, in ra những key thật sự thay đổi
func (n *Node) merge(incoming map[string]Entry, from string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for k, inc := range incoming {
		if inc.newerThan(n.store[k]) {
			n.store[k] = inc
			fmt.Printf("[%s] Memory State Updated by %s -> key='%s' %s\n", n.Name, from, k, inc)
		}
	}
}

func (n *Node) handle(req RPC) RPC {
	switch req.Type {
	case "GET":
		n.mu.Lock()
		defer n.mu.Unlock()
		return RPC{Entry: n.store[req.Key]}
	case "PUT":
		n.mu.Lock()
		defer n.mu.Unlock()
		if req.Entry.newerThan(n.store[req.Key]) {
			n.store[req.Key] = req.Entry
		}
		return RPC{Entry: n.store[req.Key]}
	case "GOSSIP_SYNC": // PUSH: nhận state của bên gọi; PULL: trả lại state sau khi gộp
		n.merge(req.Store, "gossip push")
		return RPC{Store: n.snapshot()}
	}
	return RPC{}
}

func (n *Node) serve() {
	for {
		conn, err := n.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req RPC
			if json.NewDecoder(c).Decode(&req) == nil {
				_ = json.NewEncoder(c).Encode(n.handle(req))
			}
		}(conn)
	}
}

func call(addr string, req RPC) (RPC, error) {
	conn, err := net.DialTimeout("tcp", addr, rpcTimeout)
	if err != nil {
		return RPC{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(rpcTimeout))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return RPC{}, err
	}
	var resp RPC
	err = json.NewDecoder(conn).Decode(&resp)
	return resp, err
}

// PushPull thực hiện 1 phiên anti-entropy hai chiều với peer
func (n *Node) PushPull(peer *Node) {
	fmt.Printf("[GOSSIP] %s initiates Push-Pull Anti-Entropy with %s\n", n.Name, peer.Name)
	resp, err := call(peer.Addr, RPC{Type: "GOSSIP_SYNC", Store: n.snapshot()})
	if err != nil {
		fmt.Printf("[GOSSIP] %s: peer %s unreachable\n", n.Name, peer.Name)
		return
	}
	n.merge(resp.Store, "gossip pull")
}

// StartGossip: mỗi chu kỳ chọn NGẪU NHIÊN một peer để đồng bộ
func (n *Node) StartGossip(interval time.Duration) {
	go func() {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-n.stop:
				return
			case <-t.C:
				n.PushPull(n.peers[rand.Intn(len(n.peers))])
			}
		}
	}()
}

func NewCluster(size int) ([]*Node, error) {
	var nodes []*Node
	for i := 1; i <= size; i++ {
		n, err := NewNode(fmt.Sprintf("S%d", i))
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	for _, n := range nodes {
		for _, p := range nodes {
			if p != n {
				n.peers = append(n.peers, p)
			}
		}
	}
	return nodes, nil
}

// ============================================================================
// 2. CLIENT PROXY: GIFFORD QUORUM
// ============================================================================

type Client struct {
	nodes  []*Node
	NR, NW int
}

func NewClient(nodes []*Node, nr, nw int) (*Client, error) {
	n := len(nodes)
	if nr < 1 || nw < 1 || nr > n || nw > n {
		return nil, fmt.Errorf("NR, NW phải nằm trong 1..%d", n)
	}
	if nr+nw <= n {
		return nil, fmt.Errorf("vi phạm NR + NW > N (%d + %d <= %d)", nr, nw, n)
	}
	if 2*nw <= n {
		return nil, fmt.Errorf("vi phạm NW > N/2 (%d <= %d/2)", nw, n)
	}
	return &Client{nodes: nodes, NR: nr, NW: nw}, nil
}

// read hỏi lần lượt theo order tới khi đủ NR phản hồi; node sập thì bỏ qua và hỏi node kế.
func (c *Client) read(key string, order []*Node) (Entry, []string, error) {
	var best Entry
	var from []string
	for _, n := range order {
		if len(from) == c.NR {
			break
		}
		if resp, err := call(n.Addr, RPC{Type: "GET", Key: key}); err == nil {
			from = append(from, fmt.Sprintf("%s:v%d", n.Name, resp.Entry.Version))
			if resp.Entry.newerThan(best) {
				best = resp.Entry
			}
		}
	}
	if len(from) < c.NR {
		return Entry{}, from, fmt.Errorf("%w: read got %d/%d", ErrNoQuorum, len(from), c.NR)
	}
	return best, from, nil
}

func (c *Client) reversed() []*Node {
	var out []*Node
	for i := len(c.nodes) - 1; i >= 0; i-- {
		out = append(out, c.nodes[i])
	}
	return out
}

// Get đọc từ cuối danh sách (S5, S4, ...) để thấy rõ read quorum vẫn giao với write quorum (S1, S2, ...)
func (c *Client) Get(key string) (string, error) {
	e, from, err := c.read(key, c.reversed())
	if err != nil {
		fmt.Printf("[CLIENT] Read key='%s' (NR=%d) -> %v\n", key, c.NR, err)
		return "", err
	}
	if e.Version == 0 || e.IsTombstone {
		fmt.Printf("[CLIENT] Read key='%s' (NR=%d) from %v -> NOT FOUND (highest: Ver %d, tombstone=%v)\n", key, c.NR, from, e.Version, e.IsTombstone)
		return "", ErrNotFound
	}
	fmt.Printf("[CLIENT] Read key='%s' (NR=%d) from %v -> highest version: %s\n", key, c.NR, from, e)
	return e.Value, nil
}

func (c *Client) write(key string, e Entry) error {
	latest, _, err := c.read(key, c.nodes)
	if err != nil {
		return err
	}
	e.Version = latest.Version + 1
	var acks []string
	for _, n := range c.nodes {
		if len(acks) == c.NW {
			break
		}
		if _, err := call(n.Addr, RPC{Type: "PUT", Key: key, Entry: e}); err == nil {
			acks = append(acks, fmt.Sprintf("[%s] Write ACK Ver %d", n.Name, e.Version))
		}
	}
	fmt.Println(strings.Join(acks, " | "))
	if len(acks) < c.NW {
		return fmt.Errorf("%w: write got %d/%d ACK", ErrNoQuorum, len(acks), c.NW)
	}
	return nil
}

func (c *Client) Put(key, val string) error {
	fmt.Printf("[CLIENT] Write key='%s' val='%s' (NW=%d)\n", key, val, c.NW)
	return c.write(key, Entry{Value: val})
}

// Delete không xóa bản ghi mà ghi Death Certificate với version cao hơn
func (c *Client) Delete(key string) error {
	fmt.Printf("[CLIENT] Delete key='%s' -> Written as Tombstone (NW=%d)\n", key, c.NW)
	return c.write(key, Entry{IsTombstone: true})
}

func converged(nodes []*Node, key string, want Entry) bool {
	for _, n := range nodes {
		if n.snapshot()[key] != want {
			return false
		}
	}
	return true
}

func waitConverged(nodes []*Node, key string, want Entry, timeout time.Duration) bool {
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if converged(nodes, key, want) {
			return true
		}
	}
	return false
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	nr := flag.Int("nr", 3, "read quorum NR")
	nw := flag.Int("nw", 3, "write quorum NW")
	interval := flag.Duration("interval", 2*time.Second, "chu kỳ gossip")
	flag.Parse()

	fmt.Println("=== LAB 08: DISTRIBUTED GOSSIP & GIFFORD QUORUM KV STORE ===")
	nodes, err := NewCluster(5)
	check(err)
	for _, n := range nodes {
		defer n.Close()
	}
	client, err := NewClient(nodes, *nr, *nw)
	if err != nil {
		fmt.Println("[CLIENT] Cấu hình quorum bị từ chối:", err)
		return
	}
	fmt.Printf("[SYSTEM] 5 replicas over TCP | N=5 NR=%d NW=%d | gossip every %v\n", *nr, *nw, *interval)

	fmt.Println("\n--- 1. QUORUM WRITE / READ ---")
	check(client.Put("user1", "Bob"))
	for _, n := range nodes {
		fmt.Printf("[SYSTEM] %s holds Ver %d\n", n.Name, n.snapshot()["user1"].Version)
	}
	_, err = client.Get("user1")
	check(err)

	fmt.Println("\n--- 2. PUSH-PULL ANTI-ENTROPY ---")
	nodes[2].PushPull(nodes[3])

	fmt.Println("\n--- 3. TOMBSTONE: node cũ (S4 còn 'Bob' Ver 1) không làm sống lại dữ liệu đã xóa ---")
	check(client.Delete("user1"))
	nodes[3].PushPull(nodes[0])
	if _, err := client.Get("user1"); !errors.Is(err, ErrNotFound) {
		panic("deleted key came back")
	}

	fmt.Printf("\n--- 4. GOSSIP ĐỊNH KỲ MỖI %v, CHỌN PEER NGẪU NHIÊN ---\n", *interval)
	start := time.Now()
	for _, n := range nodes {
		n.StartGossip(*interval)
	}
	if !waitConverged(nodes, "user1", Entry{Version: 2, IsTombstone: true}, 30**interval) {
		panic("gossip did not converge")
	}
	fmt.Printf("[SYSTEM] All nodes successfully converged via Tombstone gossip after %v.\n", time.Since(start).Round(100*time.Millisecond))
}
