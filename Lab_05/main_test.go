package main

import "testing"

func TestTwoPhaseCommitAndRecovery(t *testing.T) {
	d101, d102, p2Recovered := run2PCDemo(t.TempDir())
	if d101 != "GLOBAL_ABORT" {
		t.Fatalf("Tx 101 expected GLOBAL_ABORT, got %s", d101)
	}
	if d102 != "GLOBAL_COMMIT" {
		t.Fatalf("Tx 102 expected GLOBAL_COMMIT, got %s", d102)
	}
	if p2Recovered != "GLOBAL_COMMIT" {
		t.Fatalf("Tx 103 P2 recovery expected GLOBAL_COMMIT, got %s", p2Recovered)
	}
}
