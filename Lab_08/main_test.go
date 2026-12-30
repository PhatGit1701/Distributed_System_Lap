package main

import (
	"errors"
	"testing"
	"time"
)

func setup(t *testing.T, nr, nw int) ([]*Node, *Client) {
	t.Helper()
	nodes, err := NewCluster(5)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, n := range nodes {
			n.Close()
		}
	})
	c, err := NewClient(nodes, nr, nw)
	if err != nil {
		t.Fatal(err)
	}
	return nodes, c
}

func TestQuorumRules(t *testing.T) {
	nodes, _ := setup(t, 3, 3)
	for _, tc := range []struct {
		nr, nw int
		valid  bool
	}{{3, 3, true}, {1, 5, true}, {2, 4, true}, {2, 2, false}, {5, 1, false}, {2, 3, false}, {0, 5, false}, {6, 5, false}} {
		if _, err := NewClient(nodes, tc.nr, tc.nw); (err == nil) != tc.valid {
			t.Errorf("NR=%d NW=%d: err=%v", tc.nr, tc.nw, err)
		}
	}
}

func TestReadsLatestInEveryValidConfig(t *testing.T) {
	for _, q := range [][2]int{{3, 3}, {1, 5}, {2, 4}} {
		_, c := setup(t, q[0], q[1])
		for _, v := range []string{"1", "2", "3"} {
			if err := c.Put("k", v); err != nil {
				t.Fatal(err)
			}
			if got, err := c.Get("k"); err != nil || got != v {
				t.Errorf("NR=%d NW=%d: got %q err=%v, want %q", q[0], q[1], got, err, v)
			}
		}
	}
}

func TestToleratesTwoCrashesNotThree(t *testing.T) {
	nodes, c := setup(t, 3, 3)
	if err := c.Put("k", "1"); err != nil {
		t.Fatal(err)
	}
	nodes[0].Close()
	nodes[1].Close()
	if err := c.Put("k", "2"); err != nil {
		t.Fatal(err)
	}
	if got, err := c.Get("k"); err != nil || got != "2" {
		t.Fatalf("got %q err=%v", got, err)
	}
	nodes[2].Close()
	if err := c.Put("k", "3"); !errors.Is(err, ErrNoQuorum) {
		t.Fatalf("err=%v", err)
	}
	if _, err := c.Get("k"); !errors.Is(err, ErrNoQuorum) {
		t.Fatalf("err=%v", err)
	}
}

func TestPushPullIsBidirectional(t *testing.T) {
	nodes, _ := setup(t, 3, 3)
	a, b := nodes[0], nodes[1]
	a.store["x"] = Entry{Value: "a", Version: 1}
	b.store["y"] = Entry{Value: "b", Version: 1}
	a.PushPull(b)
	if b.snapshot()["x"].Value != "a" || a.snapshot()["y"].Value != "b" {
		t.Fatalf("a=%v b=%v", a.snapshot(), b.snapshot())
	}
}

func TestTombstoneIsNotResurrected(t *testing.T) {
	nodes, c := setup(t, 3, 3)
	if err := c.Put("k", "v"); err != nil {
		t.Fatal(err)
	}
	nodes[2].PushPull(nodes[4]) // S5 giữ bản sống Ver 1
	if err := c.Delete("k"); err != nil {
		t.Fatal(err)
	}
	for _, n := range nodes {
		n.StartGossip(20 * time.Millisecond)
	}
	if !waitConverged(nodes, "k", Entry{Version: 2, IsTombstone: true}, 5*time.Second) {
		t.Fatal("không hội tụ về tombstone")
	}
	if _, err := c.Get("k"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err=%v", err)
	}
	if err := c.Put("k", "again"); err != nil { // tạo lại sau khi xóa vẫn được, Ver 3
		t.Fatal(err)
	}
	if got, err := c.Get("k"); err != nil || got != "again" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestSameVersionConflictConverges(t *testing.T) {
	nodes, _ := setup(t, 3, 3)
	nodes[0].store["k"] = Entry{Value: "a", Version: 1}
	nodes[1].store["k"] = Entry{Value: "b", Version: 1}
	nodes[0].PushPull(nodes[1])
	if nodes[0].snapshot()["k"] != nodes[1].snapshot()["k"] {
		t.Fatal("hai node chọn hai bản khác nhau")
	}
}
