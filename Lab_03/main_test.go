package main

import "testing"

func TestConcurrencyOperator(t *testing.T) {
	a, b, c := VectorClock{2, 1, 0}, VectorClock{0, 0, 1}, VectorClock{2, 2, 0}
	if !a.IsConcurrent(b) || !b.IsConcurrent(a) {
		t.Fatal("expected [2,1,0] || [0,0,1]")
	}
	if a.IsConcurrent(c) || a.IsConcurrent(a) {
		t.Fatal("[2,1,0] -> [2,2,0] là nhân quả, không phải đồng thời")
	}
}

func TestReceiveRules(t *testing.T) {
	out := make(chan Event, 1)
	p := &Process{ID: 1, Lamport: 7, Vector: VectorClock{1, 4, 0}, Out: out}
	p.Receive(Message{From: 0, Lamport: 3, Vector: VectorClock{3, 1, 2}})
	if p.Lamport != 8 {
		t.Errorf("Lamport = %d, want max(7,3)+1 = 8", p.Lamport)
	}
	if want := (VectorClock{3, 5, 2}); p.Vector != want {
		t.Errorf("Vector = %v, want %v", p.Vector, want)
	}
	if e := <-out; !e.Conflict() {
		t.Error("[3,1,2] || [1,4,0] phải báo conflict")
	}
}

func TestSlideTrace(t *testing.T) {
	ev, conflicts := runSlideScenario()
	want := []struct {
		pid, l int
		v      VectorClock
	}{{0, 1, VectorClock{1, 0, 0}}, {0, 2, VectorClock{2, 0, 0}}, {1, 3, VectorClock{2, 1, 0}}, {2, 1, VectorClock{0, 0, 1}}}
	if len(ev) != len(want) {
		t.Fatalf("got %d events", len(ev))
	}
	for i, w := range want {
		if ev[i].PID != w.pid || ev[i].Lamport != w.l || ev[i].Vector != w.v {
			t.Errorf("event %d = %+v, want %+v", i, ev[i], w)
		}
	}
	if conflicts == 0 {
		t.Error("phải phát hiện [0,0,1] || [2,1,0]")
	}
}

// Kiểm tra bất biến trên nhiều lần chạy ngẫu nhiên: message nào gửi cũng được nhận,
// và a -> b (theo vector) luôn kéo theo L(a) < L(b).
func TestRandomSimulationInvariants(t *testing.T) {
	total := 0
	for seed := int64(1); seed <= 5; seed++ {
		ev, conflicts := runRandomSimulation(12, seed)
		total += conflicts
		sent, recv := 0, 0
		for _, e := range ev {
			switch e.Kind {
			case "SEND":
				sent++
			case "RECV":
				recv++
			}
		}
		if sent != recv {
			t.Fatalf("seed %d: sent=%d recv=%d", seed, sent, recv)
		}
		for _, a := range ev {
			for _, b := range ev {
				if a.Vector != b.Vector && a.Vector.Leq(b.Vector) && a.Lamport >= b.Lamport {
					t.Fatalf("seed %d: %v -> %v nhưng L %d >= %d", seed, a.Vector, b.Vector, a.Lamport, b.Lamport)
				}
			}
		}
	}
	if total == 0 {
		t.Error("5 lần chạy ngẫu nhiên không có conflict nào, bộ phát hiện có vấn đề")
	}
}
