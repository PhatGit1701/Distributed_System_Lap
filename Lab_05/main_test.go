package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScenarios(t *testing.T) {
	r := runDemo(t.TempDir())
	want := Result{"GLOBAL_ABORT", "GLOBAL_COMMIT", "GLOBAL_COMMIT", "COMMITTED"}
	if r != want {
		t.Fatalf("got %+v, want %+v", r, want)
	}
}

func TestWALOrder(t *testing.T) {
	dir := t.TempDir()
	runDemo(dir)
	for file, want := range map[string]string{
		"coordinator.wal": "START_2PC 101\nGLOBAL_ABORT 101\nSTART_2PC 102\nGLOBAL_COMMIT 102\nSTART_2PC 103\nGLOBAL_COMMIT 103\n",
		"P2.wal":          "VOTE_COMMIT 101\nGLOBAL_ABORT 101\nVOTE_COMMIT 102\nGLOBAL_COMMIT 102\nVOTE_COMMIT 103\nGLOBAL_COMMIT 103\n",
	} {
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || string(b) != want {
			t.Errorf("%s:\n%s\nwant:\n%s err=%v", file, b, want, err)
		}
	}
}

// Participant chết trước khi bỏ phiếu -> timeout -> phải ABORT
func TestVoteTimeoutAborts(t *testing.T) {
	dir := t.TempDir()
	c := NewCoordinator(dir)
	defer c.Close()
	p1, p2 := NewParticipant("P1", dir), NewParticipant("P2", dir)
	defer p1.Close()
	p2.Close()
	c.Participants = []string{p1.Addr, p2.Addr}
	if d := c.ExecuteTx(1); d != "GLOBAL_ABORT" || p1.State(1) != "ABORTED" {
		t.Fatalf("decision=%s P1=%s", d, p1.State(1))
	}
}

// Coordinator chết sau START_2PC: P1 bị block ở READY, chỉ thoát khi Coordinator khởi động lại
func TestCoordinatorCrashBlocksThenAborts(t *testing.T) {
	dir := t.TempDir()
	c := NewCoordinator(dir)
	p := NewParticipant("P1", dir)
	defer p.Close()
	appendWAL(c.WALPath, "START_2PC", 7)
	if _, err := rpc(p.Addr, TwoPCMsg{Type: "VOTE_REQUEST", TxID: 7}); err != nil {
		t.Fatal(err)
	}
	c.Close()
	if p.Recover(c.Addr) != 1 || p.State(7) != "READY" {
		t.Fatal("khi Coordinator chết, participant READY không được tự quyết định")
	}
	c2 := NewCoordinator(dir)
	defer c2.Close()
	if p.Recover(c2.Addr) != 0 || p.State(7) != "ABORTED" {
		t.Fatalf("sau khi Coordinator reboot, state=%s", p.State(7))
	}
}
