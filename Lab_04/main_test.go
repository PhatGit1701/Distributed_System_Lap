package main

import (
	"testing"
	"time"
)

func newCluster(t *testing.T) Cluster {
	t.Helper()
	c, err := NewCluster(5)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c
}

// Không ai gọi StartElection bằng tay: heartbeat phải tự phát hiện P5 chết
func TestBullyElectsP4WhenP5Crashes(t *testing.T) {
	c := newCluster(t)
	c[5].Crash()
	if !c.WaitLeader(4, 5*time.Second) {
		t.Fatal("P1..P4 không hội tụ về P4")
	}
}

func TestNoElectionWhileLeaderAlive(t *testing.T) {
	c := newCluster(t)
	time.Sleep(time.Second) // vài chu kỳ heartbeat
	if !c.WaitLeader(5, time.Second) {
		t.Fatal("leader không được đổi khi P5 vẫn sống")
	}
}

func TestCascadingLeaderCrash(t *testing.T) {
	c := newCluster(t)
	c[5].Crash()
	if !c.WaitLeader(4, 5*time.Second) {
		t.Fatal("không hội tụ về P4")
	}
	c[4].Crash()
	if !c.WaitLeader(3, 8*time.Second) {
		t.Fatal("không hội tụ về P3")
	}
}

func TestTwoSimultaneousCrashes(t *testing.T) {
	c := newCluster(t)
	c[5].Crash()
	c[4].Crash()
	if !c.WaitLeader(3, 8*time.Second) {
		t.Fatal("không hội tụ về P3")
	}
}

// P4 chết giữa chừng: đã trả OK nhưng chưa kịp gửi COORDINATOR -> P2, P3 phải tự bầu lại
func TestRestartWhenCoordinatorNeverArrives(t *testing.T) {
	c := newCluster(t)
	c[5].Crash()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		if _, _, electing := c[4].state(); electing {
			break
		}
	}
	c[4].Crash()
	if !c.WaitLeader(3, 8*time.Second) {
		t.Fatal("không hội tụ về P3")
	}
}
