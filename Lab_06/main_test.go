package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestValidate(t *testing.T) {
	for _, tc := range []struct {
		n, nr, nw    int
		rule1, rule2 bool // true = vi phạm
	}{
		{5, 1, 5, false, false},
		{5, 2, 4, false, false},
		{5, 3, 3, false, false},
		{5, 2, 2, true, true},
		{5, 5, 1, false, true},
		{5, 2, 3, true, false},
		{4, 3, 2, false, true}, // NW = N/2 đúng bằng một nửa -> không hợp lệ
		{4, 2, 3, false, false},
	} {
		err := Config{N: tc.n, NR: tc.nr, NW: tc.nw}.Validate()
		if errors.Is(err, ErrReadWriteOverlap) != tc.rule1 || errors.Is(err, ErrWriteWriteOverlap) != tc.rule2 {
			t.Errorf("N=%d NR=%d NW=%d: %v", tc.n, tc.nr, tc.nw, err)
		}
	}
	for _, c := range []Config{{N: 5, NR: 0, NW: 5}, {N: 5, NR: 6, NW: 5}, {}} {
		if !errors.Is(c.Validate(), ErrRange) {
			t.Errorf("%+v phải bị từ chối vì ngoài khoảng", c)
		}
	}
}

func subsets(n, k int) (out [][]int) {
	for m := 0; m < 1<<n; m++ {
		var s []int
		for i := 0; i < n; i++ {
			if m>>i&1 == 1 {
				s = append(s, i+1)
			}
		}
		if len(s) == k {
			out = append(out, s)
		}
	}
	return
}

// Vét cạn: với MỌI cấu hình N=1..5, validator chấp nhận khi và chỉ khi
// mọi cặp (write quorum, read quorum) và (write quorum, write quorum) đều hoạt động đúng.
func TestValidatorMatchesExhaustiveBehaviour(t *testing.T) {
	for n := 1; n <= 5; n++ {
		for nr := 1; nr <= n; nr++ {
			for nw := 1; nw <= n; nw++ {
				cfg, safe := Config{N: n, NR: nr, NW: nw}, true
				for _, w := range subsets(n, nw) {
					for _, r := range subsets(n, nr) {
						s := newStoreUnchecked(cfg, 1)
						s.Write("k", "new", w...)
						if v, _ := s.Read("k", r...); v.Value != "new" {
							safe = false
						}
					}
					for _, w2 := range subsets(n, nw) {
						s := newStoreUnchecked(cfg, 1)
						s.Write("k", "a", w...)
						if v, _ := s.Write("k", "b", w2...); v.Version != 2 {
							safe = false
						}
					}
				}
				if valid := cfg.Validate() == nil; valid != safe {
					t.Errorf("N=%d NR=%d NW=%d: validator=%v, thực tế an toàn=%v", n, nr, nw, valid, safe)
				}
			}
		}
	}
}

func TestReadHeavyAndWriteHeavyWorkloads(t *testing.T) {
	cost := func(nr, nw, readPct int) float64 {
		c, stale := runWorkload(Config{N: 5, NR: nr, NW: nw}, 4000, readPct, 3)
		if stale != 0 {
			t.Errorf("NR=%d NW=%d đọc cũ %d lần", nr, nw, stale)
		}
		return c
	}
	if cost(1, 5, 90) >= cost(3, 3, 90) {
		t.Error("tải đọc nhiều: NR=1 NW=5 phải rẻ hơn NR=3 NW=3")
	}
	if cost(3, 3, 10) >= cost(1, 5, 10) {
		t.Error("tải ghi nhiều: NR=3 NW=3 phải rẻ hơn NR=1 NW=5")
	}
	if _, stale := runWorkload(Config{N: 5, NR: 2, NW: 2}, 4000, 50, 3); stale == 0 {
		t.Error("NR=2 NW=2 phải để lộ dữ liệu cũ")
	}
}

func TestCrashTolerance(t *testing.T) {
	for _, c := range configs[:3] {
		for down := 0; down <= c.N; down++ {
			t.Run(fmt.Sprintf("NR%d_NW%d_down%d", c.NR, c.NW, down), func(t *testing.T) {
				s, err := NewStore(c, 1)
				if err != nil {
					t.Fatal(err)
				}
				for i := 1; i <= down; i++ {
					s.SetUp(false, i)
				}
				if _, err := s.Read("k"); (err == nil) != (down <= c.N-c.NR) {
					t.Errorf("read err=%v", err)
				}
				if _, err := s.Write("k", "x"); (err == nil) != (down <= c.N-c.NW) {
					t.Errorf("write err=%v", err)
				}
			})
		}
	}
}

func TestRejectedWriteLeavesNoTrace(t *testing.T) {
	s, err := NewStore(Config{N: 5, NR: 3, NW: 3}, 1)
	if err != nil {
		t.Fatal(err)
	}
	s.Write("k", "old")
	s.SetUp(false, 1, 2, 3)
	if _, err := s.Write("k", "new"); !errors.Is(err, ErrNoQuorum) {
		t.Fatalf("err=%v", err)
	}
	for _, r := range s.replicas {
		if r.data["k"].Value == "new" {
			t.Fatalf("%s bị ghi dở", r.Name)
		}
	}
}
