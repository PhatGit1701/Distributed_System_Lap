package main

import "testing"

func TestQuorumRulesAndGossipTombstone(t *testing.T) {
	if err := ValidateQuorum(5, 2, 2); err == nil {
		t.Fatalf("expected NR=2, NW=2 on N=5 to be rejected")
	}
	if err := ValidateQuorum(5, 3, 3); err != nil {
		t.Fatalf("expected NR=3, NW=3 on N=5 to be valid: %v", err)
	}

	s4Val, converged := runGossipQuorumDemo()
	if s4Val != "Bob" {
		t.Fatalf("expected S4 to receive Bob via Push-Pull, got %q", s4Val)
	}
	if !converged {
		t.Fatalf("expected all 5 nodes to converge on Tombstone Ver 2")
	}
}
