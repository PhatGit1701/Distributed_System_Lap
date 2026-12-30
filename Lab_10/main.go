package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Cây khóa nhị phân LKH lưu trong mảng, N = 8 thành viên, chiều cao h = 3:
//
//	nút 1        : Root Group Key K_0
//	nút 2..7     : KEK trung gian
//	nút 8..15    : khóa lá, thành viên i giữ nút 8+i
//	cha của nút k: k/2
const (
	MaxMembers = 8
	Height     = 3
)

func leafOf(member int) int { return MaxMembers + member }

var verbose atomic.Bool // tắt log chi tiết trong lúc dựng nhóm ban đầu

// ============================================================================
// 1. AES-256-GCM
// ============================================================================

func newKey() []byte {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		panic(err)
	}
	return k
}

func gcm(key []byte) cipher.AEAD {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	a, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	return a
}

// seal trả về nonce || ciphertext || tag. context (AAD) ràng buộc bản mã với mục đích sử dụng.
func seal(key, plain []byte, context string) []byte {
	a := gcm(key)
	nonce := make([]byte, a.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		panic(err)
	}
	return a.Seal(nonce, nonce, plain, []byte(context))
}

func open(key, sealed []byte, context string) ([]byte, error) {
	a := gcm(key)
	if len(sealed) < a.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	return a.Open(nil, sealed[:a.NonceSize()], sealed[a.NonceSize():], []byte(context))
}

// ============================================================================
// 2. BẢN TIN SOCKET
// ============================================================================

// RekeyBlock: khóa mới của NodeID, mã hóa bằng khóa mà người nhận đang giữ tại nút Under
type RekeyBlock struct {
	NodeID int    `json:"node_id"`
	Under  int    `json:"under"`
	NewKEK []byte `json:"new_kek"`
}

func rekeyContext(node int) string { return fmt.Sprintf("rekey:%d", node) }

type Packet struct {
	Type string `json:"type"` // client -> server: JOIN, LEAVE, SEND | server -> nhóm: REKEY, MULTICAST | trả lời: OK, ERROR

	// client -> server. Body mã hóa bằng khóa lá nên đồng thời xác thực người gửi.
	MemberID int    `json:"member_id"`
	Addr     string `json:"addr,omitempty"`
	Body     []byte `json:"body,omitempty"`

	// REKEY
	Event       string       `json:"event,omitempty"`         // JOIN hoặc LEAVE
	RekeyNodeID int          `json:"rekey_node_id,omitempty"` // lá vừa thay đổi
	Blocks      []RekeyBlock `json:"blocks,omitempty"`

	Error string `json:"error,omitempty"`
}

type SendRequest struct {
	Action  string `json:"action"`
	Message string `json:"message"`
}

func listenAndServe(handle func(Packet) Packet) (net.Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				var req Packet
				if json.NewDecoder(c).Decode(&req) == nil {
					_ = json.NewEncoder(c).Encode(handle(req))
				}
			}(conn)
		}
	}()
	return ln, nil
}

func exchange(addr string, p Packet) (Packet, error) {
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return Packet{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if err := json.NewEncoder(conn).Encode(p); err != nil {
		return Packet{}, err
	}
	var resp Packet
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return Packet{}, err
	}
	if resp.Type == "ERROR" {
		return resp, errors.New(resp.Error)
	}
	return resp, nil
}

// ============================================================================
// 3. ABAC POLICY ENGINE
// ============================================================================

type AccessRequest struct {
	Role   string    // thuộc tính Subject
	Action string    // thuộc tính Action
	Time   time.Time // thuộc tính Environment
}

// Evaluate: ALLOW IF Role == 'Publisher' AND Action == 'MULTICAST' AND 08:00 <= Time <= 18:00
func Evaluate(r AccessRequest) (bool, string) {
	minutes := r.Time.Hour()*60 + r.Time.Minute()
	switch {
	case r.Role != "Publisher":
		return false, "Subject.Role is not Publisher"
	case r.Action != "MULTICAST":
		return false, "Action is not permitted"
	case minutes < 8*60 || minutes > 18*60:
		return false, "Time is outside 08:00-18:00"
	}
	return true, "all attributes match"
}

// ============================================================================
// 4. KEY SERVER
// ============================================================================

type account struct {
	role    string
	leafKey []byte
}

type KeyServer struct {
	Addr string
	Now  func() time.Time // thay được để kiểm tra luật thời gian

	ln       net.Listener
	mu       sync.Mutex
	accounts map[int]account        // cấp phát trước qua kênh an toàn; role do server giữ, client không tự khai
	tree     [2 * MaxMembers][]byte // nil = nút chưa có thành viên nào
	online   map[int]string         // MemberID -> địa chỉ nhận multicast
	Wire     []Packet               // mọi gói đã phát lên đường truyền (góc nhìn của kẻ nghe lén)
}

func NewKeyServer() (*KeyServer, error) {
	s := &KeyServer{Now: time.Now, accounts: map[int]account{}, online: map[int]string{}}
	ln, err := listenAndServe(s.handle)
	if err != nil {
		return nil, err
	}
	s.ln, s.Addr = ln, ln.Addr().String()
	return s, nil
}

// Register cấp khóa cá nhân cho thành viên (bước ngoài băng, trước khi vào nhóm)
func (s *KeyServer) Register(member int, role string) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := newKey()
	s.accounts[member] = account{role: role, leafKey: key}
	return key
}

func (s *KeyServer) broadcast(p Packet) {
	s.Wire = append(s.Wire, p)
	var ids []int
	for id := range s.online {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		_, _ = exchange(s.online[id], p)
	}
}

func (s *KeyServer) handle(req Packet) Packet {
	s.mu.Lock()
	defer s.mu.Unlock()
	fail := func(msg string) Packet { return Packet{Type: "ERROR", Error: msg} }

	acc, ok := s.accounts[req.MemberID]
	if !ok {
		return fail("unknown member")
	}
	body, err := open(acc.leafKey, req.Body, req.Type)
	if err != nil {
		return fail("member authentication failed")
	}
	_, isMember := s.online[req.MemberID]
	if (req.Type == "JOIN") == isMember {
		return fail("invalid membership state")
	}
	switch req.Type {
	case "JOIN":
		return s.join(req.MemberID, req.Addr, acc.leafKey)
	case "LEAVE":
		s.leave(req.MemberID)
		return Packet{Type: "OK"}
	case "SEND":
		var m SendRequest
		if json.Unmarshal(body, &m) != nil {
			return fail("bad request")
		}
		now := s.Now()
		if ok, why := Evaluate(AccessRequest{Role: acc.role, Action: m.Action, Time: now}); !ok {
			fmt.Printf("[ABAC_ENGINE] Policy Evaluation DENIED for CLIENT_%d (Role=%s, Action=%s, Time=%s): %s\n",
				req.MemberID, acc.role, m.Action, now.Format("15:04"), why)
			return fail("denied by ABAC policy")
		}
		fmt.Printf("[ABAC_ENGINE] Policy Evaluation PASSED for CLIENT_%d (Role=%s, Action=%s, Time=%s)\n",
			req.MemberID, acc.role, m.Action, now.Format("15:04"))
		fmt.Println("[KEY_SERVER] Multicast Dispatch: AES-256-GCM Payload Encrypted under Root Key K_0.")
		s.broadcast(Packet{Type: "MULTICAST", Body: seal(s.tree[1], []byte(m.Message), "multicast")})
		return Packet{Type: "OK"}
	}
	return fail("unknown type")
}

// join: đổi khóa mọi nút trên đường lên gốc. Thành viên cũ nhận khóa mới của nút k mã hóa bằng
// khóa CŨ của chính nút k -> đúng h khối. Người mới không có khóa cũ nên không đọc được tin trước đó.
func (s *KeyServer) join(member int, addr string, leafKey []byte) Packet {
	leaf := leafOf(member)
	s.tree[leaf] = leafKey
	path := map[int][]byte{}
	var blocks []RekeyBlock
	for node := leaf / 2; node >= 1; node /= 2 {
		old := s.tree[node]
		s.tree[node] = newKey()
		path[node] = s.tree[node]
		if old != nil {
			blocks = append(blocks, RekeyBlock{NodeID: node, Under: node, NewKEK: seal(old, s.tree[node], rekeyContext(node))})
		}
	}
	if verbose.Load() {
		fmt.Printf("[CLIENT_%d] Joining Group... LKH Rekey Sent: %d Encrypted Blocks (h = %d).\n", member, len(blocks), Height)
	}
	s.broadcast(Packet{Type: "REKEY", Event: "JOIN", RekeyNodeID: leaf, Blocks: blocks})
	s.online[member] = addr
	raw, _ := json.Marshal(path)
	return Packet{Type: "OK", Body: seal(leafKey, raw, "path-keys")}
}

// leave: đổi khóa mọi nút trên đường lên gốc. Không thể dùng khóa cũ vì người rời nhóm đang giữ chúng,
// nên khóa mới của nút k được mã hóa bằng khóa của từng nút CON, trừ lá vừa rời đi.
func (s *KeyServer) leave(member int) {
	leaf := leafOf(member)
	delete(s.online, member)
	s.tree[leaf] = nil
	var blocks []RekeyBlock
	for node := leaf / 2; node >= 1; node /= 2 {
		left, right := s.tree[2*node], s.tree[2*node+1]
		if left == nil && right == nil {
			s.tree[node] = nil // cả nhánh không còn ai
			continue
		}
		s.tree[node] = newKey()
		for _, child := range []int{2 * node, 2*node + 1} {
			if s.tree[child] != nil {
				blocks = append(blocks, RekeyBlock{NodeID: node, Under: child, NewKEK: seal(s.tree[child], s.tree[node], rekeyContext(node))})
			}
		}
	}
	if verbose.Load() {
		fmt.Printf("[KEY_SERVER] Generated %d Rekey Blocks (<= d*h = 2*%d; the departed leaf gets none). Revoked CLIENT_%d.\n", len(blocks), Height, member)
	}
	s.broadcast(Packet{Type: "REKEY", Event: "LEAVE", RekeyNodeID: leaf, Blocks: blocks})
}

// ============================================================================
// 5. GROUP CLIENT
// ============================================================================

type Client struct {
	ID         int
	ln         net.Listener
	serverAddr string
	mu         sync.Mutex
	keys       map[int][]byte // khóa lá + KEK trên đường đi + Root Key
	Inbox      []string
}

func NewClient(id int, leafKey []byte, serverAddr string) (*Client, error) {
	c := &Client{ID: id, serverAddr: serverAddr, keys: map[int][]byte{leafOf(id): leafKey}}
	ln, err := listenAndServe(c.receive)
	if err != nil {
		return nil, err
	}
	c.ln = ln
	return c, nil
}

func (c *Client) request(typ string, body []byte) (Packet, error) {
	c.mu.Lock()
	leafKey := c.keys[leafOf(c.ID)]
	c.mu.Unlock()
	return exchange(c.serverAddr, Packet{Type: typ, MemberID: c.ID, Addr: c.ln.Addr().String(), Body: seal(leafKey, body, typ)})
}

func (c *Client) Join() error {
	resp, err := c.request("JOIN", nil)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	raw, err := open(c.keys[leafOf(c.ID)], resp.Body, "path-keys")
	if err != nil {
		return err
	}
	var path map[int][]byte
	if err := json.Unmarshal(raw, &path); err != nil {
		return err
	}
	for node, key := range path {
		c.keys[node] = key
	}
	return nil
}

func (c *Client) Leave() error {
	if verbose.Load() {
		fmt.Printf("[CLIENT_%d] Leaving Group... Executing Backward Secrecy Rekey.\n", c.ID)
	}
	_, err := c.request("LEAVE", nil)
	return err
}

func (c *Client) Send(action, msg string) error {
	raw, _ := json.Marshal(SendRequest{Action: action, Message: msg})
	_, err := c.request("SEND", raw)
	return err
}

func (c *Client) receive(p Packet) Packet {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch p.Type {
	case "REKEY":
		// Khối được xếp từ dưới lên, nên khóa vừa giải mã ở nút con dùng được ngay cho nút cha
		var updated []int
		for _, b := range p.Blocks {
			key, held := c.keys[b.Under]
			if !held {
				continue
			}
			if fresh, err := open(key, b.NewKEK, rekeyContext(b.NodeID)); err == nil {
				c.keys[b.NodeID] = fresh
				updated = append(updated, b.NodeID)
			}
		}
		if verbose.Load() && len(updated) > 0 {
			fmt.Printf("  [CLIENT_%d] Received Rekey Msg (%s) -> Updated Path Keys %v up to Root Key K_0_New.\n", c.ID, p.Event, updated)
		}
	case "MULTICAST":
		if key := c.keys[1]; key != nil {
			if pt, err := open(key, p.Body, "multicast"); err == nil {
				c.Inbox = append(c.Inbox, string(pt))
			}
		}
	}
	return Packet{Type: "OK"}
}

// Eavesdrop đưa các gói nghe lén được qua đúng logic nhận tin, trả về số tin đọc được
func (c *Client) Eavesdrop(wire []Packet) int {
	c.mu.Lock()
	spy := &Client{ID: c.ID, keys: map[int][]byte{}}
	for n, k := range c.keys {
		spy.keys[n] = k
	}
	c.mu.Unlock()
	was := verbose.Swap(false)
	defer verbose.Store(was)
	for _, p := range wire {
		spy.receive(p)
	}
	return len(spy.Inbox)
}

func (s *KeyServer) wireLen() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.Wire)
}

// newGroup đăng ký đủ 8 thành viên (CLIENT_1 là Publisher) và cho các thành viên trong joinNow vào nhóm
func newGroup(joinNow ...int) (*KeyServer, []*Client, error) {
	s, err := NewKeyServer()
	if err != nil {
		return nil, nil, err
	}
	var cs []*Client
	for id := 0; id < MaxMembers; id++ {
		role := "Subscriber"
		if id == 1 {
			role = "Publisher"
		}
		c, err := NewClient(id, s.Register(id, role), s.Addr)
		if err != nil {
			return nil, nil, err
		}
		cs = append(cs, c)
	}
	for _, id := range joinNow {
		if err := cs[id].Join(); err != nil {
			return nil, nil, err
		}
	}
	return s, cs, nil
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	fmt.Println("=== LAB 10: SECURE GROUP MULTICAST (LKH) & ABAC POLICY SIMULATOR ===")
	s, c, err := newGroup(0, 1, 2, 4, 5, 6, 7)
	check(err)
	clock := time.Date(2026, 1, 5, 10, 0, 0, 0, time.Local)
	s.Now = func() time.Time { return clock }
	verbose.Store(true)
	fmt.Printf("[KEY_SERVER] LKH Binary Tree Initialized (N=%d Members, Height h=%d). Online: 0 1 2 4 5 6 7\n", MaxMembers, Height)

	fmt.Println("\n--- 1. JOIN: thành viên mới không đọc được tin cũ ---")
	check(c[1].Send("MULTICAST", "Message before CLIENT_3 joined"))
	past := s.wireLen()
	check(c[3].Join())
	fmt.Printf("[VERIFY] CLIENT_3 decrypts %d of the past recorded messages\n", c[3].Eavesdrop(s.Wire[:past]))
	check(c[1].Send("MULTICAST", "Welcome CLIENT_3"))
	fmt.Printf("[VERIFY] CLIENT_3 inbox = %q\n", c[3].Inbox)

	fmt.Println("\n--- 2. LEAVE: thành viên đã rời không đọc được tin mới ---")
	mark := s.wireLen()
	check(c[7].Leave())
	check(c[1].Send("MULTICAST", "Top-Secret Group Alert #1"))
	fmt.Printf("[VERIFY] CLIENT_7 eavesdrops the rekey + multicast packets -> decrypts %d messages\n", c[7].Eavesdrop(s.Wire[mark:]))
	fmt.Printf("[VERIFY] CLIENT_0 last message = %q\n", c[0].Inbox[len(c[0].Inbox)-1])

	fmt.Println("\n--- 3. ABAC: Subject, Action, Time ---")
	_ = c[2].Send("MULTICAST", "I am only a Subscriber")
	_ = c[1].Send("DELETE_GROUP", "")
	clock = time.Date(2026, 1, 5, 18, 1, 0, 0, time.Local)
	_ = c[1].Send("MULTICAST", "Too late")
}
