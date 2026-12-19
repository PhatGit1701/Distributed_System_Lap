package main

import (
	"strings"
	"testing"
)

func TestVectorConcurrencyAndSimulation(t *testing.T) {
	a := VectorClock{2, 1, 0}
	b := VectorClock{0, 0, 1}
	c := VectorClock{2, 2, 0}

	if !a.IsConcurrent(b) {
		t.Fatalf("expected [2,1,0] || [0,0,1]")
	}
	if a.IsConcurrent(c) {
		t.Fatalf("expected [2,1,0] -> [2,2,0] (causal, not concurrent)")
	}

	logs := runSimulation()
	joined := strings.Join(logs, "\n")
	want := "[P2] CONFLICT DETECTED with P1! Vector [0,0,1] || [2,1,0]"
	if !strings.Contains(joined, want) {
		t.Fatalf("missing expected conflict trace %q in:\n%s", want, joined)
	}
}
