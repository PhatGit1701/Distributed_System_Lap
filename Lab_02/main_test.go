package main

import (
	"bytes"
	"testing"
)

var names = []string{"Node-A", "Node-B", "Node-C", "Node-D", "Node-E", "Node-F", "Node-G", "Node-H"}

func newRing(t *testing.T) []*ChordNode {
	t.Helper()
	nodes, err := NewRing(names)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, n := range nodes {
			n.Close()
		}
	})
	return nodes
}

func TestStubFrameRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	in := Record{Key: "k", Value: "v", Version: 3}
	if _, err := writeFrame(&buf, in); err != nil {
		t.Fatal(err)
	}
	var out Record
	if err := readFrame(&buf, &out); err != nil || out != in {
		t.Fatalf("round trip got %+v, err=%v", out, err)
	}
}

// Mọi điểm xuất phát x mọi khóa phải cho đúng successor, và không vượt quá M hop
func TestLookupCorrectFromEveryNode(t *testing.T) {
	nodes := newRing(t)
	for _, entry := range nodes {
		for _, key := range []string{"a", "b", "c", "auth", "billing", "chat-bob", "Node-A"} {
			want := nodes[0].Info
			for _, n := range nodes {
				if n.Info.ID >= hashID(key) {
					want = n.Info
					break
				}
			}
			rec, err := lookupRecursive(entry.Info.Addr, key)
			if err != nil || rec.Node != want {
				t.Fatalf("recursive %s từ %v: got %v want %v err=%v", key, entry.Info, rec.Node, want, err)
			}
			if len(rec.Hops)-1 > M {
				t.Fatalf("quá nhiều hop: %v", rec.Hops)
			}
			it, err := lookupIterative(entry.Info, key)
			if err != nil || it.Node != want {
				t.Fatalf("iterative %s: got %v want %v err=%v", key, it.Node, want, err)
			}
		}
	}
}

func TestMessagingSurvivesAddressChange(t *testing.T) {
	nodes := newRing(t)
	p1, err := NewMessagePeer("bob", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := RegisterService(nodes[0], "bob", p1.Addr()); err != nil {
		t.Fatal(err)
	}
	if _, err := SendByName(nodes[3], "bob", "1", false); err != nil {
		t.Fatal(err)
	}
	p1.Close()
	if _, err := SendByName(nodes[3], "bob", "2", false); err == nil {
		t.Fatal("địa chỉ cũ đã đóng, gửi phải lỗi")
	}
	p2, err := NewMessagePeer("bob", "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	defer p2.Close()
	if _, _, err := RegisterService(nodes[5], "bob", p2.Addr()); err != nil {
		t.Fatal(err)
	}
	if _, err := SendByName(nodes[3], "bob", "3", false); err != nil {
		t.Fatal(err)
	}
}

// Node chủ sập: mọi node còn lại vẫn tìm được dữ liệu ở bản sao trên successor
func TestLookupSurvivesOwnerCrash(t *testing.T) {
	nodes := newRing(t)
	owner, copies, err := RegisterService(nodes[0], "svc", "1.2.3.4:5")
	if err != nil || len(copies) < 3 {
		t.Fatalf("copies=%v err=%v", copies, err)
	}
	idx := 0
	for i, n := range nodes {
		if n.Info == owner {
			idx = i
		}
	}
	nodes[idx].Close()
	for i, n := range nodes {
		if i == idx {
			continue
		}
		got, lk, err := LookupService(n, "svc", false)
		if err != nil || got != "1.2.3.4:5" {
			t.Fatalf("từ %v: got %q qua %v err=%v", n.Info, got, lk.Hops, err)
		}
	}
}
