package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"
)

// --- 1. CRYPTO HELPERS: AES-256-CBC + PKCS#7 + HMAC-SHA256 ---

func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - (len(data) % blockSize)
	return append(data, bytes.Repeat([]byte{byte(pad)}, pad)...)
}

func pkcs7Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty data")
	}
	pad := int(data[len(data)-1])
	if pad <= 0 || pad > len(data) {
		return nil, errors.New("bad padding")
	}
	return data[:len(data)-pad], nil
}

func encryptAESCBC(key, plaintext []byte) (ivHex, cipherHex string) {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	iv := make([]byte, aes.BlockSize)
	_, _ = rand.Read(iv)
	padded := pkcs7Pad(plaintext, aes.BlockSize)
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)
	return hex.EncodeToString(iv), hex.EncodeToString(ct)
}

func decryptAESCBC(key []byte, ivHex, cipherHex string) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	iv, _ := hex.DecodeString(ivHex)
	ct, _ := hex.DecodeString(cipherHex)
	if len(ct)%aes.BlockSize != 0 {
		return nil, errors.New("invalid ciphertext block length")
	}
	pt := make([]byte, len(ct))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(pt, ct)
	return pkcs7Unpad(pt)
}

func computeHMAC(key []byte, ivHex, cipherHex string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(ivHex + ":" + cipherHex))
	return hex.EncodeToString(mac.Sum(nil))
}

// --- 2. PROTOCOL MESSAGES ---

type Packet struct {
	Type      string `json:"type"` // KDC_REQ, KDC_RESP, AUTH_HELLO, AUTH_CHALLENGE, AUTH_VERIFY, SECURE_RPC
	ClientID  string `json:"client_id"`
	TargetID  string `json:"target_id"`
	Nonce     int    `json:"nonce"`
	IV        string `json:"iv"`
	Payload   string `json:"payload"`
	HMAC      string `json:"hmac"`
	TicketIV  string `json:"ticket_iv"`
	TicketEnc string `json:"ticket_enc"`
	OK        bool   `json:"ok"`
	Error     string `json:"error"`
}

type Ticket struct {
	ClientID   string `json:"client_id"`
	SessionKey string `json:"session_key"` // hex 32 bytes
}

type KDCResponseBody struct {
	Nonce      int    `json:"nonce"`
	TargetID   string `json:"target_id"`
	SessionKey string `json:"session_key"`
	TicketIV   string `json:"ticket_iv"`
	TicketEnc  string `json:"ticket_enc"`
}

type RPCPayload struct {
	Method string `json:"method"`
	Key    string `json:"key"`
	Val    int    `json:"val"`
	Nonce  int    `json:"nonce"`
}

func sendPacket(addr string, p Packet) Packet {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	_ = json.NewEncoder(conn).Encode(p)
	var resp Packet
	_ = json.NewDecoder(conn).Decode(&resp)
	return resp
}

// --- 3. KDC DAEMON & SECURE RESOURCE SERVER ---

type KDCServer struct {
	Addr       string
	MasterKeys map[string][]byte
	ln         net.Listener
}

func NewKDCServer(keys map[string][]byte) *KDCServer {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	k := &KDCServer{Addr: ln.Addr().String(), MasterKeys: keys, ln: ln}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(cn net.Conn) {
				defer cn.Close()
				var req Packet
				if json.NewDecoder(cn).Decode(&req) != nil {
					return
				}
				kab := make([]byte, 32)
				_, _ = rand.Read(kab)
				kabHex := hex.EncodeToString(kab)

				// Tạo Ticket_Bob mã hóa bằng khóa chủ K_B của Server_Bob
				tBytes, _ := json.Marshal(Ticket{ClientID: req.ClientID, SessionKey: kabHex})
				tIV, tEnc := encryptAESCBC(k.MasterKeys[req.TargetID], tBytes)

				// Mã hóa phản hồi cho Client bằng khóa chủ K_A của Client
				bodyBytes, _ := json.Marshal(KDCResponseBody{
					Nonce: req.Nonce, TargetID: req.TargetID, SessionKey: kabHex,
					TicketIV: tIV, TicketEnc: tEnc,
				})
				iv, enc := encryptAESCBC(k.MasterKeys[req.ClientID], bodyBytes)
				fmt.Println("[KDC] Ticket_Bob Generated | Session Key K_AB Created.")
				_ = json.NewEncoder(cn).Encode(Packet{Type: "KDC_RESP", IV: iv, Payload: enc, OK: true})
			}(c)
		}
	}()
	return k
}

type ResourceServer struct {
	Addr       string
	MasterKey  []byte
	mu         sync.Mutex
	sessionKey []byte
	challenge  int
	usedNonces map[int]bool
	store      map[string]int
	ln         net.Listener
}

func NewResourceServer(masterKey []byte) *ResourceServer {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	s := &ResourceServer{
		Addr:       ln.Addr().String(),
		MasterKey:  masterKey,
		usedNonces: make(map[int]bool),
		store:      make(map[string]int),
		ln:         ln,
	}
	go s.serve()
	return s
}

func (s *ResourceServer) serve() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		go func(cn net.Conn) {
			defer cn.Close()
			var req Packet
			if json.NewDecoder(cn).Decode(&req) != nil {
				return
			}
			s.mu.Lock()
			defer s.mu.Unlock()

			switch req.Type {
			case "AUTH_HELLO":
				pt, err := decryptAESCBC(s.MasterKey, req.TicketIV, req.TicketEnc)
				if err != nil {
					_ = json.NewEncoder(cn).Encode(Packet{Error: "bad ticket"})
					return
				}
				var tk Ticket
				_ = json.Unmarshal(pt, &tk)
				s.sessionKey, _ = hex.DecodeString(tk.SessionKey)
				s.challenge = 10492
				chalBytes := []byte(fmt.Sprintf("%d", s.challenge))
				iv, enc := encryptAESCBC(s.sessionKey, chalBytes)
				_ = json.NewEncoder(cn).Encode(Packet{Type: "AUTH_CHALLENGE", IV: iv, Payload: enc, OK: true})

			case "AUTH_VERIFY":
				pt, err := decryptAESCBC(s.sessionKey, req.IV, req.Payload)
				if err != nil || string(pt) != fmt.Sprintf("%d", s.challenge-1) {
					_ = json.NewEncoder(cn).Encode(Packet{Error: "challenge failed"})
					return
				}
				fmt.Printf("[SERVER] Ticket_Bob Decrypted | Nonce Challenge R_B = %d Verified.\n", s.challenge)
				_ = json.NewEncoder(cn).Encode(Packet{OK: true})

			case "SECURE_RPC":
				// 1. Kiểm tra toàn vẹn HMAC-SHA256
				expectedMAC := computeHMAC(s.sessionKey, req.IV, req.Payload)
				if !hmac.Equal([]byte(expectedMAC), []byte(req.HMAC)) {
					_ = json.NewEncoder(cn).Encode(Packet{Error: "HMAC tamper detected"})
					return
				}
				// 2. Giải mã AES-CBC
				pt, err := decryptAESCBC(s.sessionKey, req.IV, req.Payload)
				if err != nil {
					_ = json.NewEncoder(cn).Encode(Packet{Error: "decrypt failed"})
					return
				}
				var rpc RPCPayload
				_ = json.Unmarshal(pt, &rpc)
				// 3. Chống phát lại (Anti-Replay Nonce check)
				if s.usedNonces[rpc.Nonce] {
					fmt.Printf("[SERVER] REPLAY ATTACK REJECTED! Nonce %d was already used.\n", rpc.Nonce)
					_ = json.NewEncoder(cn).Encode(Packet{OK: false, Error: "replay detected"})
					return
				}
				s.usedNonces[rpc.Nonce] = true
				s.store[rpc.Key] = rpc.Val
				fmt.Printf("[SERVER] HMAC Verified OK | Decrypted RPC %s('%s', %d) Executed.\n", rpc.Method, rpc.Key, rpc.Val)
				_ = json.NewEncoder(cn).Encode(Packet{OK: true})
			}
		}(c)
	}
}

func runKDCDemo() (rpcOK bool, replayBlocked bool, tamperBlocked bool) {
	keyAlice := sha256.Sum256([]byte("alice-master-secret"))
	keyBob := sha256.Sum256([]byte("bob-server-master-secret"))

	kdc := NewKDCServer(map[string][]byte{
		"Client_Alice": keyAlice[:],
		"Server_Bob":   keyBob[:],
	})
	defer kdc.ln.Close()

	srv := NewResourceServer(keyBob[:])
	defer srv.ln.Close()

	// Bước 1: Client xin Session Key + Ticket từ KDC (Needham-Schroeder)
	nonceRA := 84920
	fmt.Printf("[CLIENT] Requesting Session Key for Server_Bob from KDC (Nonce R_A = %d)...\n", nonceRA)
	kdcResp := sendPacket(kdc.Addr, Packet{
		Type: "KDC_REQ", ClientID: "Client_Alice", TargetID: "Server_Bob", Nonce: nonceRA,
	})
	kdcPlain, _ := decryptAESCBC(keyAlice[:], kdcResp.IV, kdcResp.Payload)
	var body KDCResponseBody
	_ = json.Unmarshal(kdcPlain, &body)
	if body.Nonce != nonceRA {
		panic("KDC nonce mismatch")
	}
	kab, _ := hex.DecodeString(body.SessionKey)

	// Bước 2: Chuyển Ticket_Bob sang Server_Bob & trả lời thử thách R_B - 1
	fmt.Println("[CLIENT] Decrypted KDC Response | Ticket_Bob Forwarded to Server_Bob.")
	chalResp := sendPacket(srv.Addr, Packet{
		Type: "AUTH_HELLO", TicketIV: body.TicketIV, TicketEnc: body.TicketEnc,
	})
	chalPlain, _ := decryptAESCBC(kab, chalResp.IV, chalResp.Payload)
	var rb int
	_, _ = fmt.Sscanf(string(chalPlain), "%d", &rb)
	ansIV, ansEnc := encryptAESCBC(kab, []byte(fmt.Sprintf("%d", rb-1)))
	verResp := sendPacket(srv.Addr, Packet{Type: "AUTH_VERIFY", IV: ansIV, Payload: ansEnc})
	if verResp.OK {
		fmt.Println("[CLIENT] Secure Channel Established with Server_Bob!")
	}

	// Bước 3: Gửi lệnh Secure RPC mã hóa AES-CBC kèm HMAC-SHA256
	rpcBytes, _ := json.Marshal(RPCPayload{Method: "Write", Key: "Balance", Val: 500, Nonce: 9001})
	iv, enc := encryptAESCBC(kab, rpcBytes)
	mac := computeHMAC(kab, iv, enc)
	rpcPkt := Packet{Type: "SECURE_RPC", IV: iv, Payload: enc, HMAC: mac}

	fmt.Println("[CLIENT] Executing Secure RPC: Write('Balance', 500) | AES-CBC + HMAC-SHA256 Sent.")
	res1 := sendPacket(srv.Addr, rpcPkt)
	rpcOK = res1.OK

	// Bước 4: Kẻ tấn công phát lại (Replay) đúng gói tin vừa bắt được -> bị chặn bởi Nonce
	fmt.Println("[ATTACKER] Replaying captured encrypted RPC packet...")
	resReplay := sendPacket(srv.Addr, rpcPkt)
	replayBlocked = !resReplay.OK

	// Bước 5: Kẻ tấn công sửa bản mã -> bị chặn bởi HMAC-SHA256
	tampered := rpcPkt
	tampered.HMAC = "0000badhmac"
	resTamper := sendPacket(srv.Addr, tampered)
	tamperBlocked = !resTamper.OK
	return
}

func main() {
	fmt.Println("=== LAB 09: SECURE RPC & KDC AUTHENTICATION PROXY SIMULATOR ===")
	runKDCDemo()
}
