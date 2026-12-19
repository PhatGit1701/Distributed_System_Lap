package main

import "testing"

func TestNeedhamSchroederSecureRPCAndAntiReplay(t *testing.T) {
	rpcOK, replayBlocked, tamperBlocked := runKDCDemo()
	if !rpcOK {
		t.Fatalf("expected valid Secure RPC to succeed")
	}
	if !replayBlocked {
		t.Fatalf("expected replayed RPC packet to be rejected")
	}
	if !tamperBlocked {
		t.Fatalf("expected HMAC-tampered RPC packet to be rejected")
	}
}
