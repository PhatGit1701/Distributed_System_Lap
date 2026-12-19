package main

import "testing"

func TestBullyElectsP4WhenP5Crashes(t *testing.T) {
	newLeader := runBullyDemo()
	if newLeader != 4 {
		t.Fatalf("expected P4 to win Bully election after P5 crash, got P%d", newLeader)
	}
}
