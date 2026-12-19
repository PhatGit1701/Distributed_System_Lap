package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

// Cây nhị phân LKH với N=8 lá (chiều cao h=3):
// Chỉ số mảng 1..15: Node 1 là Root Group Key (K_0), Node 2..7 là KEK trung gian, Node 8..15 là khóa lá của Client 0..7
const (
	MaxMembers = 8
	TreeSize   = 16 // dùng 1..15
)

func randomKey() []byte {
	k := make([]byte, 32) // AES-256 (32 bytes)
	_, _ = rand.Read(k)
	return k
}

func encryptGCM(key, plaintext []byte) string {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	nonce := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(nonce)
	ct := gcm.Seal(nonce, nonce, plaintext, nil)
	return hex.EncodeToString(ct)
}

func decryptGCM(key []byte, cipherHex string) ([]byte, error) {
	raw, err := hex.DecodeString(cipherHex)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return nil, fmt.Errorf("ciphertext too short")
	}
	return gcm.Open(nil, raw[:ns], raw[ns:], nil)
}

// RekeyBlock là 1 khối {TargetNodeID, NewKey} được mã hóa bằng khóa con ChildNodeID
type RekeyBlock struct {
	TargetNode int    `json:"target_node"`
	ChildNode  int    `json:"child_node"`
	CipherHex  string `json:"cipher_hex"`
}

type GroupPacket struct {
	Type       string       `json:"type"` // REKEY, MULTICAST
	Event      string       `json:"event"`
	Blocks     []RekeyBlock `json:"blocks"`
	PayloadEnc string       `json:"payload_enc"`
}

// ABACCheck kiểm tra chính sách Attribute-Based Access Control: Role == 'Publisher' VÀ 08 <= Hour <= 18
func ABACCheck(role string, hour int) bool {
	return role == "Publisher" && hour >= 8 && hour <= 18
}

type GroupClient struct {
	MemberID int
	Role     string
	Addr     string
	mu       sync.Mutex
	Keys     map[int][]byte // Lưu các khóa từ Lá -> Gốc (Node 1)
	Messages []string
	ln       net.Listener
}

func NewGroupClient(memberID int, role string, initialPath map[int][]byte) *GroupClient {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	cp := make(map[int][]byte, len(initialPath))
	for k, v := range initialPath {
		cp[k] = append([]byte(nil), v...)
	}
	c := &GroupClient{
		MemberID: memberID,
		Role:     role,
		Addr:     ln.Addr().String(),
		Keys:     cp,
		ln:       ln,
	}
	go c.serve()
	return c
}

func (c *GroupClient) Close() { _ = c.ln.Close() }

func (c *GroupClient) serve() {
	for {
		conn, err := c.ln.Accept()
		if err != nil {
			return
		}
		go func(cn net.Conn) {
			defer cn.Close()
			var pkt GroupPacket
			if json.NewDecoder(cn).Decode(&pkt) != nil {
				return
			}
			c.mu.Lock()
			defer c.mu.Unlock()

			switch pkt.Type {
			case "REKEY":
				// Duyệt từ dưới lên: nếu Client giữ khóa của ChildNode thì giải mã lấy khóa mới của TargetNode
				updated := false
				for _, b := range pkt.Blocks {
					if childKey, ok := c.Keys[b.ChildNode]; ok {
						if newKey, err := decryptGCM(childKey, b.CipherHex); err == nil {
							c.Keys[b.TargetNode] = newKey
							updated = true
						}
					}
				}
				if updated {
					fmt.Printf("  [CLIENT_%d] Received Rekey (%s) -> Updated Path Keys to new Root Key K_0.\n", c.MemberID, pkt.Event)
				}
			case "MULTICAST":
				if rootKey, ok := c.Keys[1]; ok {
					if pt, err := decryptGCM(rootKey, pkt.PayloadEnc); err == nil {
						c.Messages = append(c.Messages, string(pt))
					}
				}
			}
			_ = json.NewEncoder(cn).Encode(map[string]bool{"ok": true})
		}(conn)
	}
}

type LKHKeyServer struct {
	Tree    [TreeSize][]byte
	Active  [TreeSize]bool
	Clients map[int]string // MemberID -> TCP Addr
}

func NewLKHKeyServer() *LKHKeyServer {
	s := &LKHKeyServer{Clients: make(map[int]string)}
	for i := 1; i < TreeSize; i++ {
		s.Tree[i] = randomKey()
	}
	fmt.Println("[KEY_SERVER] LKH Binary Tree Initialized (N=8 Members, Height h=3).")
	return s
}

func (s *LKHKeyServer) broadcast(pkt GroupPacket) {
	for _, addr := range s.Clients {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			continue
		}
		_ = json.NewEncoder(conn).Encode(pkt)
		var ack map[string]bool
		_ = json.NewDecoder(conn).Decode(&ack)
		_ = conn.Close()
	}
}

// Join thêm thành viên mới và đổi toàn bộ khóa trên đường đi lên gốc (Forward Secrecy - h khối)
func (s *LKHKeyServer) Join(memberID int, role string) *GroupClient {
	leaf := 8 + memberID
	s.Tree[leaf] = randomKey()
	s.Active[leaf] = true

	// Sinh khóa mới cho các nút cha từ dưới lên gốc và tạo các khối mã hóa O(log N)
	var blocks []RekeyBlock
	for node := leaf / 2; node >= 1; node /= 2 {
		s.Active[node] = true
		s.Tree[node] = randomKey()
	}
	for node := leaf / 2; node >= 1; node /= 2 {
		for _, child := range []int{2 * node, 2*node + 1} {
			if child != leaf && s.Active[child] {
				blocks = append(blocks, RekeyBlock{
					TargetNode: node,
					ChildNode:  child,
					CipherHex:  encryptGCM(s.Tree[child], s.Tree[node]),
				})
			}
		}
	}

	if len(s.Clients) > 0 {
		fmt.Printf("[CLIENT_%d] Joining Group... LKH Rekey Sent: %d Encrypted Blocks (O(log N)).\n", memberID, len(blocks))
		s.broadcast(GroupPacket{Type: "REKEY", Event: fmt.Sprintf("JOIN_%d", memberID), Blocks: blocks})
	}

	pathKeys := make(map[int][]byte)
	for cur := leaf; cur >= 1; cur /= 2 {
		pathKeys[cur] = s.Tree[cur]
	}
	cl := NewGroupClient(memberID, role, pathKeys)
	s.Clients[memberID] = cl.Addr
	return cl
}

// Leave thu hồi thành viên rời nhóm (Backward Secrecy): đổi khóa từ cha của lá lên gốc, mã hóa cho các nhánh con còn lại
func (s *LKHKeyServer) Leave(memberID int) int {
	leaf := 8 + memberID
	s.Active[leaf] = false
	delete(s.Clients, memberID) // Ngừng gửi gói rekey nhưng giả sử kẻ rời nhóm vẫn nghe lén được đường truyền

	for node := leaf / 2; node >= 1; node /= 2 {
		s.Tree[node] = randomKey()
	}
	var blocks []RekeyBlock
	for node := leaf / 2; node >= 1; node /= 2 {
		for _, child := range []int{2 * node, 2*node + 1} {
			if child != leaf && s.Active[child] {
				blocks = append(blocks, RekeyBlock{
					TargetNode: node,
					ChildNode:  child,
					CipherHex:  encryptGCM(s.Tree[child], s.Tree[node]),
				})
			}
		}
	}
	fmt.Printf("[CLIENT_%d] Leaving Group... Executing Backward Secrecy Rekey (%d Encrypted Blocks <= 2*h).\n", memberID, len(blocks))
	s.broadcast(GroupPacket{Type: "REKEY", Event: fmt.Sprintf("LEAVE_%d", memberID), Blocks: blocks})
	return len(blocks)
}

// Multicast kiểm tra ABAC rồi mã hóa thông điệp bằng AES-256-GCM dưới Root Key K_0
func (s *LKHKeyServer) Multicast(sender *GroupClient, hour int, msg string) (string, bool) {
	if !ABACCheck(sender.Role, hour) {
		fmt.Printf("[ABAC_ENGINE] Policy DENIED for CLIENT_%d (Role=%s, Hour=%02d:00)\n", sender.MemberID, sender.Role, hour)
		return "", false
	}
	fmt.Printf("[ABAC_ENGINE] Policy PASSED for CLIENT_%d (Role=%s, Hour=%02d:00) -> Dispatching AES-256-GCM Multicast.\n",
		sender.MemberID, sender.Role, hour)
	enc := encryptGCM(s.Tree[1], []byte(msg))
	s.broadcast(GroupPacket{Type: "MULTICAST", PayloadEnc: enc})
	return enc, true
}

func runLKHDemo() (activeCanRead bool, revokedCannotRead bool, abacDenied bool) {
	srv := NewLKHKeyServer()
	var clients []*GroupClient
	for id := 0; id < 8; id++ {
		role := "Subscriber"
		if id == 1 {
			role = "Publisher"
		}
		cl := srv.Join(id, role)
		clients = append(clients, cl)
	}
	defer func() {
		for _, cl := range clients {
			cl.Close()
		}
	}()

	// 1. Thử gửi từ Subscriber -> ABAC từ chối
	_, okSub := srv.Multicast(clients[2], 10, "Unauthorized broadcast")
	abacDenied = !okSub

	// 2. Client 7 rời nhóm -> Backward Secrecy Rekey (tối đa 2*h = 6 khối mã hóa cho N=8)
	revokedClient := clients[7]
	srv.Leave(7)

	// 3. Publisher gửi tin lúc 10:00 (trong khung 08:00-18:00) -> Thành công
	cipherHex, okPub := srv.Multicast(clients[1], 10, "Top-Secret Group Alert #1")
	if !okPub {
		panic("expected publisher multicast to pass ABAC")
	}

	// Kiểm chứng: Client 0 còn trong nhóm giải mã được, còn Client 7 đã bị thu hồi KHÔNG giải mã được bản mã mới
	clients[0].mu.Lock()
	activeCanRead = len(clients[0].Messages) == 1 && clients[0].Messages[0] == "Top-Secret Group Alert #1"
	clients[0].mu.Unlock()

	revokedClient.mu.Lock()
	oldRoot := revokedClient.Keys[1]
	revokedClient.mu.Unlock()
	_, errDecrypt := decryptGCM(oldRoot, cipherHex)
	revokedCannotRead = errDecrypt != nil
	fmt.Printf("[VERIFY] Active CLIENT_0 decrypted=%v | Revoked CLIENT_7 blocked=%v\n", activeCanRead, revokedCannotRead)
	return
}

func main() {
	fmt.Println("=== LAB 10: SECURE GROUP MULTICAST (LKH) & ABAC POLICY SIMULATOR ===")
	runLKHDemo()
}
