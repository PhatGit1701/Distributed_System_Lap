package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

const ticketLifetime = 5 * time.Minute

var ErrTampered = errors.New("HMAC verification failed")

// ============================================================================
// 1. CRYPTO: AES-256-CBC + HMAC-SHA256 theo kiểu Encrypt-then-MAC
// ============================================================================

func randomBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

func newNonce() uint32 { return binary.BigEndian.Uint32(randomBytes(4)) }

// Sealed là dữ liệu đã mã hóa kèm checksum
type Sealed struct {
	IV     []byte `json:"iv"`
	Cipher []byte `json:"cipher"`
	HMAC   []byte `json:"hmac"`
}

// computeMAC ký lên (context, IV, ciphertext). Khóa MAC tách khỏi khóa AES.
// context ràng buộc bản mã với mục đích của nó, nên request không thể đem dùng làm response.
func computeMAC(key []byte, context string, iv, ct []byte) []byte {
	kdf := hmac.New(sha256.New, key)
	kdf.Write([]byte("mac-key"))
	mac := hmac.New(sha256.New, kdf.Sum(nil))
	fmt.Fprintf(mac, "%d:%s", len(context), context)
	mac.Write(iv)
	mac.Write(ct)
	return mac.Sum(nil)
}

func seal(key []byte, context string, v any) Sealed {
	plain, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	pad := aes.BlockSize - len(plain)%aes.BlockSize // PKCS#7
	plain = append(plain, bytes.Repeat([]byte{byte(pad)}, pad)...)
	iv := randomBytes(aes.BlockSize)
	ct := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, plain)
	return Sealed{IV: iv, Cipher: ct, HMAC: computeMAC(key, context, iv, ct)}
}

// open kiểm tra HMAC TRƯỚC khi giải mã
func open(key []byte, context string, s Sealed, out any) error {
	if !hmac.Equal(computeMAC(key, context, s.IV, s.Cipher), s.HMAC) {
		return ErrTampered
	}
	if len(s.IV) != aes.BlockSize || len(s.Cipher) == 0 || len(s.Cipher)%aes.BlockSize != 0 {
		return errors.New("malformed ciphertext")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	pt := make([]byte, len(s.Cipher))
	cipher.NewCBCDecrypter(block, s.IV).CryptBlocks(pt, s.Cipher)
	pad := int(pt[len(pt)-1])
	if pad < 1 || pad > aes.BlockSize || !bytes.HasSuffix(pt, bytes.Repeat([]byte{byte(pad)}, pad)) {
		return errors.New("bad padding")
	}
	return json.Unmarshal(pt[:len(pt)-pad], out)
}

// ============================================================================
// 2. BẢN TIN GIAO THỨC
// ============================================================================

type Packet struct {
	Type     string `json:"type"` // KDC_REQ, KDC_RESP, AUTH_HELLO, AUTH_CHALLENGE, AUTH_VERIFY, AUTH_OK, SECURE_RPC, RPC_RESP, ERROR
	ClientID string `json:"client_id,omitempty"`
	TargetID string `json:"target_id,omitempty"`
	Nonce    uint32 `json:"nonce,omitempty"`
	Ticket   Sealed `json:"ticket"`
	Body     Sealed `json:"body"`
	Error    string `json:"error,omitempty"`
}

type Ticket struct { // mã hóa bằng K_B, client không đọc được
	ClientID   string    `json:"client_id"`
	SessionKey []byte    `json:"session_key"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type KDCReply struct { // mã hóa bằng K_A
	Nonce      uint32 `json:"nonce"`
	TargetID   string `json:"target_id"`
	SessionKey []byte `json:"session_key"`
	Ticket     Sealed `json:"ticket"`
}

type RPCRequest struct {
	Method string `json:"method"` // Write, Read
	Key    string `json:"key"`
	Val    int    `json:"val"`
	Nonce  uint32 `json:"nonce"`
}

type RPCReply struct {
	OK    bool   `json:"ok"`
	Val   int    `json:"val"`
	Error string `json:"error"`
	Nonce uint32 `json:"nonce"` // nhắc lại nonce của request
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
				_ = c.SetDeadline(time.Now().Add(5 * time.Second))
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

func fail(msg string) Packet { return Packet{Type: "ERROR", Error: msg} }

// ============================================================================
// 3. KDC DAEMON
// ============================================================================

type KDC struct {
	Addr       string
	ln         net.Listener
	masterKeys map[string][]byte // khóa bí mật dài hạn chia sẻ giữa KDC và từng bên
}

func NewKDC(keys map[string][]byte) (*KDC, error) {
	k := &KDC{masterKeys: keys}
	ln, err := listenAndServe(k.handle)
	if err != nil {
		return nil, err
	}
	k.ln, k.Addr = ln, ln.Addr().String()
	return k, nil
}

func (k *KDC) handle(req Packet) Packet {
	ka, okA := k.masterKeys[req.ClientID]
	kb, okB := k.masterKeys[req.TargetID]
	if req.Type != "KDC_REQ" || !okA || !okB {
		return fail("unknown principal")
	}
	kab := randomBytes(32)
	ticket := seal(kb, "ticket", Ticket{ClientID: req.ClientID, SessionKey: kab, ExpiresAt: time.Now().Add(ticketLifetime)})
	fmt.Printf("[KDC] Ticket for %s Generated | Session Key K_AB Created.\n", req.TargetID)
	return Packet{Type: "KDC_RESP", Body: seal(ka, "kdc-reply", KDCReply{
		Nonce: req.Nonce, TargetID: req.TargetID, SessionKey: kab, Ticket: ticket,
	})}
}

// ============================================================================
// 4. SECURE RESOURCE SERVER
// ============================================================================

type session struct {
	key       []byte
	challenge uint32
	used      map[uint32]bool // các nonce RPC đã xử lý trong phiên này
}

type ResourceServer struct {
	Addr      string
	ln        net.Listener
	masterKey []byte
	mu        sync.Mutex
	pending   map[string]*session // đã nhận ticket, chưa qua thử thách R_B
	active    map[string]*session // đã xác thực xong, được phép gọi RPC
	store     map[string]int
}

func NewResourceServer(masterKey []byte) (*ResourceServer, error) {
	s := &ResourceServer{masterKey: masterKey, pending: map[string]*session{}, active: map[string]*session{}, store: map[string]int{}}
	ln, err := listenAndServe(s.handle)
	if err != nil {
		return nil, err
	}
	s.ln, s.Addr = ln, ln.Addr().String()
	return s, nil
}

func (s *ResourceServer) handle(req Packet) Packet {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch req.Type {
	case "AUTH_HELLO":
		var tk Ticket
		if open(s.masterKey, "ticket", req.Ticket, &tk) != nil || tk.ClientID != req.ClientID {
			fmt.Println("[SERVER] REJECTED: invalid ticket.")
			return fail("invalid ticket")
		}
		if time.Now().After(tk.ExpiresAt) {
			return fail("ticket expired")
		}
		ss := &session{key: tk.SessionKey, challenge: newNonce(), used: map[uint32]bool{}}
		s.pending[tk.ClientID] = ss
		return Packet{Type: "AUTH_CHALLENGE", Body: seal(ss.key, "challenge", ss.challenge)}

	case "AUTH_VERIFY":
		ss := s.pending[req.ClientID]
		delete(s.pending, req.ClientID) // mỗi thử thách chỉ được trả lời một lần
		var answer uint32
		if ss == nil || open(ss.key, "challenge-response", req.Body, &answer) != nil || answer != ss.challenge-1 {
			return fail("challenge failed")
		}
		s.active[req.ClientID] = ss
		fmt.Printf("[SERVER] Ticket Decrypted | Nonce Challenge R_B = %d Verified (got R_B - 1).\n", ss.challenge)
		return Packet{Type: "AUTH_OK"}

	case "SECURE_RPC":
		ss := s.active[req.ClientID]
		if ss == nil {
			fmt.Println("[SERVER] REJECTED: no authenticated session.")
			return fail("not authenticated")
		}
		var rpc RPCRequest
		if err := open(ss.key, "rpc-request", req.Body, &rpc); err != nil {
			fmt.Printf("[SERVER] REJECTED: %v.\n", err)
			return fail(err.Error())
		}
		if ss.used[rpc.Nonce] {
			fmt.Printf("[SERVER] REPLAY ATTACK REJECTED! Nonce %d was already used.\n", rpc.Nonce)
			return fail("replay detected")
		}
		ss.used[rpc.Nonce] = true
		reply := RPCReply{OK: true, Nonce: rpc.Nonce}
		switch rpc.Method {
		case "Write":
			s.store[rpc.Key] = rpc.Val
			reply.Val = rpc.Val
		case "Read":
			reply.Val = s.store[rpc.Key]
		default:
			reply.OK, reply.Error = false, "unknown method"
		}
		fmt.Printf("[SERVER] HMAC Verified OK | Decrypted RPC %s('%s', %d) Execution Successful=%v.\n", rpc.Method, rpc.Key, rpc.Val, reply.OK)
		return Packet{Type: "RPC_RESP", Body: seal(ss.key, "rpc-reply", reply)}
	}
	return fail("unknown message type")
}

// ============================================================================
// 5. CLIENT
// ============================================================================

type Client struct {
	ID         string
	masterKey  []byte
	serverAddr string
	kab        []byte
	LastPacket Packet // gói vừa gửi, để kịch bản tấn công "nghe lén" dùng lại
}

// Connect chạy trọn chuỗi 5 bước Needham-Schroeder
func (c *Client) Connect(kdcAddr, target string) error {
	ra := newNonce()
	fmt.Printf("[CLIENT] Requesting Session Key for %s from KDC (Nonce R_A = %d)...\n", target, ra)
	resp, err := exchange(kdcAddr, Packet{Type: "KDC_REQ", ClientID: c.ID, TargetID: target, Nonce: ra}) // (1)
	if err != nil {
		return err
	}
	var kr KDCReply
	if err := open(c.masterKey, "kdc-reply", resp.Body, &kr); err != nil { // (2)
		return err
	}
	if kr.Nonce != ra || kr.TargetID != target {
		return errors.New("KDC reply is not for this request")
	}
	fmt.Printf("[CLIENT] Decrypted Response | Ticket Forwarded to %s.\n", target)
	resp, err = exchange(c.serverAddr, Packet{Type: "AUTH_HELLO", ClientID: c.ID, Ticket: kr.Ticket}) // (3)
	if err != nil {
		return err
	}
	var rb uint32
	if err := open(kr.SessionKey, "challenge", resp.Body, &rb); err != nil { // (4)
		return err
	}
	if _, err := exchange(c.serverAddr, Packet{Type: "AUTH_VERIFY", ClientID: c.ID, // (5)
		Body: seal(kr.SessionKey, "challenge-response", rb-1)}); err != nil {
		return err
	}
	c.kab = kr.SessionKey
	fmt.Printf("[CLIENT] Secure Channel Established with %s!\n", target)
	return nil
}

func (c *Client) Call(method, key string, val int) (RPCReply, error) {
	req := RPCRequest{Method: method, Key: key, Val: val, Nonce: newNonce()}
	c.LastPacket = Packet{Type: "SECURE_RPC", ClientID: c.ID, Body: seal(c.kab, "rpc-request", req)}
	fmt.Printf("[CLIENT] Executing Secure RPC: %s('%s', %d) | Encrypted Payload + HMAC Sent.\n", method, key, val)
	fmt.Printf("[WIRE]   cipher=%x... hmac=%x...\n", c.LastPacket.Body.Cipher[:16], c.LastPacket.Body.HMAC[:8])
	resp, err := exchange(c.serverAddr, c.LastPacket)
	if err != nil {
		return RPCReply{}, err
	}
	var out RPCReply
	if err := open(c.kab, "rpc-reply", resp.Body, &out); err != nil {
		return out, err
	}
	if out.Nonce != req.Nonce {
		return out, errors.New("reply does not match request")
	}
	fmt.Printf("[CLIENT] Reply HMAC Verified OK | ok=%v val=%d\n", out.OK, out.Val)
	return out, nil
}

func newSystem() (*KDC, *ResourceServer, *Client, error) {
	keyAlice := sha256.Sum256([]byte("alice-master-secret")) // khóa mẫu cho bài lab
	keyBob := sha256.Sum256([]byte("bob-server-master-secret"))
	kdc, err := NewKDC(map[string][]byte{"Client_Alice": keyAlice[:], "Server_Bob": keyBob[:]})
	if err != nil {
		return nil, nil, nil, err
	}
	srv, err := NewResourceServer(keyBob[:])
	if err != nil {
		return nil, nil, nil, err
	}
	return kdc, srv, &Client{ID: "Client_Alice", masterKey: keyAlice[:], serverAddr: srv.Addr}, nil
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	fmt.Println("=== LAB 09: SECURE RPC & KDC AUTHENTICATION PROXY SIMULATOR ===")
	kdc, srv, alice, err := newSystem()
	check(err)
	defer kdc.ln.Close()
	defer srv.ln.Close()

	fmt.Println("\n--- 1. NEEDHAM-SCHROEDER HANDSHAKE ---")
	check(alice.Connect(kdc.Addr, "Server_Bob"))

	fmt.Println("\n--- 2. SECURE RPC (AES-256-CBC + HMAC-SHA256) ---")
	_, err = alice.Call("Write", "Balance", 500)
	check(err)
	captured := alice.LastPacket
	_, err = alice.Call("Read", "Balance", 0)
	check(err)

	fmt.Println("\n--- 3. TẤN CÔNG ---")
	fmt.Println("[ATTACKER] Replaying captured Write packet...")
	_, err = exchange(srv.Addr, captured)
	fmt.Println("[ATTACKER] Result:", err)

	fmt.Println("[ATTACKER] Flipping one ciphertext bit...")
	tampered := captured
	tampered.Body.Cipher = bytes.Clone(captured.Body.Cipher)
	tampered.Body.Cipher[0] ^= 1
	_, err = exchange(srv.Addr, tampered)
	fmt.Println("[ATTACKER] Result:", err)

	fmt.Println("[ATTACKER] Sending RPC without handshake, as Client_Mallory...")
	stranger := captured
	stranger.ClientID = "Client_Mallory"
	_, err = exchange(srv.Addr, stranger)
	fmt.Println("[ATTACKER] Result:", err)

	fmt.Println("[ATTACKER] Forging a ticket without K_B...")
	_, err = exchange(srv.Addr, Packet{Type: "AUTH_HELLO", ClientID: "Client_Alice",
		Ticket: seal(randomBytes(32), "ticket", Ticket{ClientID: "Client_Alice", SessionKey: randomBytes(32), ExpiresAt: time.Now().Add(time.Hour)})})
	fmt.Println("[ATTACKER] Result:", err)
}
