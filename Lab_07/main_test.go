package main

import (
	"errors"
	"testing"
	"time"
)

const k = "x"

func setup(t *testing.T) []*Replica {
	t.Helper()
	reps, err := newReplicas()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, r := range reps {
			r.Close()
		}
	})
	return reps
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p *SessionProxy, target int, want string) {
	t.Helper()
	got, err := p.Read(target, k)
	if err != nil || got != want {
		t.Fatalf("read S%d = %q (err=%v), want %q", target+1, got, err, want)
	}
}

func TestReadYourWrites(t *testing.T) {
	a := &SessionProxy{Client: "A", replicas: setup(t)}
	ok(t, a.Write(0, k, "1"))
	if a.VWrite != (Vec{1, 0, 0}) {
		t.Fatalf("V_write = %v", a.VWrite)
	}
	read(t, a, 1, "1")
	read(t, a, 2, "1")
}

func TestMonotonicReads(t *testing.T) {
	reps := setup(t)
	a, b := &SessionProxy{Client: "A", replicas: reps}, &SessionProxy{Client: "B", replicas: reps}
	ok(t, b.Write(1, k, "new"))
	read(t, a, 1, "new")
	if a.VWrite != (Vec{}) || a.VRead != (Vec{0, 1, 0}) {
		t.Fatalf("V_write=%v V_read=%v", a.VWrite, a.VRead)
	}
	read(t, a, 2, "new") // S3 chưa có gì, chỉ V_read bắt được lỗi này
}

// Client không ràng buộc phiên thì được phép đọc bản cũ: proxy không đồng bộ thừa
func TestNoUnneededSync(t *testing.T) {
	reps := setup(t)
	a, b := &SessionProxy{Client: "A", replicas: reps}, &SessionProxy{Client: "B", replicas: reps}
	ok(t, a.Write(0, k, "1"))
	read(t, b, 1, "")
}

// Ghi sau khi đã đọc bản mới hơn ở replica khác: bản ghi sau phải thắng ở mọi nơi
func TestLaterWriteWinsEverywhere(t *testing.T) {
	reps := setup(t)
	a, b := &SessionProxy{Client: "A", replicas: reps}, &SessionProxy{Client: "B", replicas: reps}
	ok(t, b.Write(1, k, "b1"))
	ok(t, b.Write(1, k, "b2"))
	read(t, a, 1, "b2")
	ok(t, a.Write(2, k, "a-final")) // S3 đang trống, đồng hồ cục bộ thấp hơn S2
	for i := range reps {
		read(t, a, i, "a-final")
	}
}

func TestFetchReturnsOnlyMissingOps(t *testing.T) {
	reps := setup(t)
	a := &SessionProxy{Client: "A", replicas: reps}
	for _, v := range []string{"1", "2", "3"} {
		ok(t, a.Write(0, k, v))
	}
	r, err := call(reps[0].Addr, RPC{Type: "FETCH_OPS", Clock: Vec{2, 0, 0}})
	ok(t, err)
	if len(r.Ops) != 1 || r.Ops[0].Value != "3" {
		t.Fatalf("ops = %+v", r.Ops)
	}
}

func TestStallsUntilWriteSetArrives(t *testing.T) {
	reps := setup(t)
	a := &SessionProxy{Client: "A", replicas: reps[:]}
	ok(t, a.Write(0, k, "1"))
	src := reps[0].Addr
	hidden := *a
	hidden.replicas = []*Replica{{Name: "S1", Addr: "127.0.0.1:1"}, reps[1], reps[2]} // proxy không tới được S1
	go func() {
		time.Sleep(300 * time.Millisecond)
		_, _ = propagate(src, reps[2].Addr) // S3 nhận được dữ liệu muộn
	}()
	read(t, &hidden, 1, "1")
}

func TestRejectsWhenUnavailable(t *testing.T) {
	reps := setup(t)
	a := &SessionProxy{Client: "A", replicas: reps}
	ok(t, a.Write(0, k, "1"))
	reps[0].Close()
	if _, err := a.Read(1, k); !errors.Is(err, ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
}
