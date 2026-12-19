package main

import "testing"

func TestLKHBackwardSecrecyAndABAC(t *testing.T) {
	activeOK, revokedBlocked, abacDenied := runLKHDemo()
	if !abacDenied {
		t.Fatalf("expected non-Publisher role to be denied by ABAC")
	}
	if !activeOK {
		t.Fatalf("expected active group member to decrypt AES-256-GCM multicast")
	}
	if !revokedBlocked {
		t.Fatalf("expected departing member to fail decrypting post-leave multicast (Backward Secrecy)")
	}
	if ABACCheck("Publisher", 21) {
		t.Fatalf("expected off-hours (21:00) to be denied by ABAC")
	}
}
