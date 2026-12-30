package main

import (
	"bytes"
	"testing"
	"time"
)

func setup(t *testing.T) (*KDC, *ResourceServer, *Client) {
	t.Helper()
	kdc, srv, c, err := newSystem()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { kdc.ln.Close(); srv.ln.Close() })
	return kdc, srv, c
}

func rejected(t *testing.T, srv *ResourceServer, p Packet, want string) {
	t.Helper()
	if _, err := exchange(srv.Addr, p); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestHandshakeAndRPC(t *testing.T) {
	kdc, _, c := setup(t)
	if err := c.Connect(kdc.Addr, "Server_Bob"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Call("Write", "Balance", 500); err != nil {
		t.Fatal(err)
	}
	if r, err := c.Call("Read", "Balance", 0); err != nil || r.Val != 500 {
		t.Fatalf("r=%+v err=%v", r, err)
	}
	if bytes.Contains(c.LastPacket.Body.Cipher, []byte("Balance")) {
		t.Error("nội dung lộ dạng rõ")
	}
}

func TestReplayAndTamper(t *testing.T) {
	kdc, srv, c := setup(t)
	if err := c.Connect(kdc.Addr, "Server_Bob"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Call("Write", "k", 1); err != nil {
		t.Fatal(err)
	}
	p := c.LastPacket
	rejected(t, srv, p, "replay detected")

	for name, mutate := range map[string]func(*Sealed){
		"cipher":   func(s *Sealed) { s.Cipher[0] ^= 1 },
		"iv":       func(s *Sealed) { s.IV[0] ^= 1 },
		"hmac":     func(s *Sealed) { s.HMAC[0] ^= 1 },
		"iv ngắn":  func(s *Sealed) { s.IV = s.IV[:3] },
		"mất hmac": func(s *Sealed) { s.HMAC = nil },
	} {
		t.Run(name, func(t *testing.T) {
			q := p
			q.Body = Sealed{bytes.Clone(p.Body.IV), bytes.Clone(p.Body.Cipher), bytes.Clone(p.Body.HMAC)}
			mutate(&q.Body)
			rejected(t, srv, q, ErrTampered.Error())
		})
	}
}

func TestRPCRequiresFinishedHandshake(t *testing.T) {
	kdc, srv, c := setup(t)
	rejected(t, srv, Packet{Type: "SECURE_RPC", ClientID: c.ID}, "not authenticated")

	// Có ticket nhưng chưa trả lời thử thách R_B thì vẫn chưa được gọi RPC
	resp, err := exchange(kdc.Addr, Packet{Type: "KDC_REQ", ClientID: c.ID, TargetID: "Server_Bob", Nonce: 1})
	if err != nil {
		t.Fatal(err)
	}
	var kr KDCReply
	if err := open(c.masterKey, "kdc-reply", resp.Body, &kr); err != nil {
		t.Fatal(err)
	}
	if _, err := exchange(srv.Addr, Packet{Type: "AUTH_HELLO", ClientID: c.ID, Ticket: kr.Ticket}); err != nil {
		t.Fatal(err)
	}
	rejected(t, srv, Packet{Type: "SECURE_RPC", ClientID: c.ID, Body: seal(kr.SessionKey, "rpc-request", RPCRequest{Method: "Write"})}, "not authenticated")
	rejected(t, srv, Packet{Type: "AUTH_VERIFY", ClientID: c.ID, Body: seal(kr.SessionKey, "challenge-response", uint32(7))}, "challenge failed")
}

func TestTicketChecks(t *testing.T) {
	kdc, srv, c := setup(t)
	mk := func(key []byte, id string, exp time.Duration) Sealed {
		return seal(key, "ticket", Ticket{ClientID: id, SessionKey: randomBytes(32), ExpiresAt: time.Now().Add(exp)})
	}
	rejected(t, srv, Packet{Type: "AUTH_HELLO", ClientID: c.ID, Ticket: mk(randomBytes(32), c.ID, time.Hour)}, "invalid ticket")
	rejected(t, srv, Packet{Type: "AUTH_HELLO", ClientID: "Mallory", Ticket: mk(srv.masterKey, c.ID, time.Hour)}, "invalid ticket")
	rejected(t, srv, Packet{Type: "AUTH_HELLO", ClientID: c.ID, Ticket: mk(srv.masterKey, c.ID, -time.Second)}, "ticket expired")
	if _, err := exchange(kdc.Addr, Packet{Type: "KDC_REQ", ClientID: "Mallory", TargetID: "Server_Bob"}); err == nil {
		t.Error("KDC phải từ chối principal lạ")
	}
}
