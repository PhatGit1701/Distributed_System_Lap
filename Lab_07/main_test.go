package main

import "testing"

func TestReadYourWritesAndMonotonicReads(t *testing.T) {
	ryw, mr := runSessionDemo()
	if ryw != "Alice" {
		t.Fatalf("expected Read-Your-Writes to return Alice, got %q", ryw)
	}
	if mr != "Bob" {
		t.Fatalf("expected Monotonic Reads to return Bob, got %q", mr)
	}
}
