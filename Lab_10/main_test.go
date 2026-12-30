package main

import (
	"testing"
	"time"
)

func at(h, m int) time.Time { return time.Date(2026, 1, 5, h, m, 0, 0, time.Local) }

func setup(t *testing.T, join ...int) (*KeyServer, []*Client) {
	t.Helper()
	s, cs, err := newGroup(join...)
	if err != nil {
		t.Fatal(err)
	}
	s.Now = func() time.Time { return at(10, 0) }
	t.Cleanup(func() {
		s.ln.Close()
		for _, c := range cs {
			c.ln.Close()
		}
	})
	return s, cs
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestABAC(t *testing.T) {
	for _, tc := range []struct {
		role, action string
		at           time.Time
		want         bool
	}{
		{"Publisher", "MULTICAST", at(10, 0), true},
		{"Publisher", "MULTICAST", at(8, 0), true},
		{"Publisher", "MULTICAST", at(18, 0), true},
		{"Publisher", "MULTICAST", at(7, 59), false},
		{"Publisher", "MULTICAST", at(18, 1), false},
		{"Subscriber", "MULTICAST", at(10, 0), false},
		{"Publisher", "DELETE_GROUP", at(10, 0), false},
	} {
		if got, why := Evaluate(AccessRequest{tc.role, tc.action, tc.at}); got != tc.want {
			t.Errorf("%s %s %s = %v (%s)", tc.role, tc.action, tc.at.Format("15:04"), got, why)
		}
	}
}

func TestRekeyBlockCounts(t *testing.T) {
	s, c := setup(t, 0, 1, 2, 4, 5, 6, 7)
	must(t, c[3].Join())
	if n := len(s.Wire[len(s.Wire)-1].Blocks); n != Height {
		t.Errorf("join: %d khối, want %d", n, Height)
	}
	must(t, c[7].Leave())
	if n := len(s.Wire[len(s.Wire)-1].Blocks); n != 2*Height-1 {
		t.Errorf("leave: %d khối, want %d", n, 2*Height-1)
	}
}

func TestNewMemberCannotReadPast(t *testing.T) {
	s, c := setup(t, 0, 1, 2)
	must(t, c[1].Send("MULTICAST", "old"))
	n := len(s.Wire)
	must(t, c[3].Join())
	if got := c[3].Eavesdrop(s.Wire[:n]); got != 0 {
		t.Errorf("đọc được %d tin cũ", got)
	}
	must(t, c[1].Send("MULTICAST", "new"))
	if len(c[3].Inbox) != 1 || c[3].Inbox[0] != "new" {
		t.Errorf("inbox = %q", c[3].Inbox)
	}
}

func TestDepartedMembersCannotReadFuture(t *testing.T) {
	s, c := setup(t, 0, 1, 2, 3, 4, 5, 6, 7)
	n := len(s.Wire)
	must(t, c[7].Leave())
	must(t, c[6].Leave()) // cả cặp anh em cùng rời -> nhánh trống
	must(t, c[1].Send("MULTICAST", "secret"))
	for _, id := range []int{6, 7} {
		if got := c[id].Eavesdrop(s.Wire[n:]); got != 0 {
			t.Errorf("CLIENT_%d đọc được %d tin mới", id, got)
		}
	}
	for id := 0; id < 6; id++ {
		if len(c[id].Inbox) != 1 {
			t.Errorf("CLIENT_%d inbox = %q", id, c[id].Inbox)
		}
	}
	must(t, c[7].Join()) // vào lại được
	must(t, c[1].Send("MULTICAST", "again"))
	if len(c[7].Inbox) != 1 || c[7].Inbox[0] != "again" {
		t.Errorf("sau khi vào lại: %q", c[7].Inbox)
	}
}

func TestRequestsAreAuthenticated(t *testing.T) {
	s, c := setup(t, 0, 1, 2)
	// CLIENT_2 giả làm Publisher CLIENT_1 bằng khóa của mình
	forged := Packet{Type: "SEND", MemberID: 1, Body: seal(c[2].keys[leafOf(2)], []byte(`{"action":"MULTICAST"}`), "SEND")}
	if _, err := exchange(s.Addr, forged); err == nil {
		t.Error("yêu cầu giả mạo phải bị từ chối")
	}
	if err := c[5].Send("MULTICAST", "x"); err == nil {
		t.Error("chưa vào nhóm thì không được gửi")
	}
	if err := c[2].Send("MULTICAST", "x"); err == nil {
		t.Error("Subscriber phải bị ABAC từ chối")
	}
}
