package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const path = "/docs/a.txt"

func setup(t *testing.T) (*Server, string) {
	t.Helper()
	base := t.TempDir()
	s, err := NewServer(base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s, base
}

func write(t *testing.T, c *Client, data string) string {
	t.Helper()
	fh, err := c.Create(path)
	if err == nil {
		err = c.Write(fh, data)
	}
	if err == nil {
		err = c.CloseFile(fh)
	}
	if err != nil {
		t.Fatal(err)
	}
	return fh
}

func read(t *testing.T, c *Client, fh, want string) {
	t.Helper()
	if got, err := c.Read(fh); err != nil || got != want {
		t.Fatalf("%s read %q err=%v, want %q", c.Name, got, err, want)
	}
}

func open(t *testing.T, c *Client) string {
	t.Helper()
	fh, err := c.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return fh
}

func TestHandleAndLookup(t *testing.T) {
	s, _ := setup(t)
	a, b := NewClient("A", s.Addr, time.Hour), NewClient("B", s.Addr, time.Hour)
	if _, err := a.Open(path); err == nil || err.Error() != "ENOENT" {
		t.Errorf("err=%v, want ENOENT", err)
	}
	fh := write(t, a, "x")
	if got := open(t, b); got != fh {
		t.Errorf("handle khác nhau: %s %s", got, fh)
	}
	if _, err := a.call(RPC{Op: "READ", Handle: "0xBAD"}); err == nil || err.Error() != "ESTALE" {
		t.Errorf("err=%v, want ESTALE", err)
	}
}

func TestTTLAndCloseToOpen(t *testing.T) {
	s, _ := setup(t)
	const ttl = 200 * time.Millisecond
	a, b := NewClient("A", s.Addr, ttl), NewClient("B", s.Addr, ttl)
	fh := write(t, a, "v1")
	open(t, b)
	read(t, b, fh, "v1")

	if err := a.Write(fh, "v2"); err != nil {
		t.Fatal(err)
	}
	read(t, b, fh, "v1") // chưa Close thì không ai khác thấy
	if err := a.CloseFile(fh); err != nil {
		t.Fatal(err)
	}
	time.Sleep(ttl)
	read(t, b, fh, "v2")

	c := NewClient("C", s.Addr, time.Hour) // TTL rất dài: chỉ Open mới làm mới được
	open(t, c)
	read(t, c, fh, "v2")
	write(t, a, "v3")
	read(t, c, fh, "v2")
	open(t, c)
	read(t, c, fh, "v3")
}

func countBlocks(t *testing.T, base string) int {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(base, "DataNode_*", "*.blk"))
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
}

func TestReplicationRecovery(t *testing.T) {
	s, base := setup(t)
	c := NewClient("A", s.Addr, time.Hour)
	data := strings.Repeat("0123456789", 10) // 100 byte -> 7 chunk
	fh := write(t, c, data)
	if n := countBlocks(t, base); n != 14 {
		t.Fatalf("có %d block, want 7 x 2", n)
	}
	if err := os.RemoveAll(filepath.Join(base, "DataNode_2")); err != nil {
		t.Fatal(err)
	}
	if !waitFor(s.HDFS.FullyReplicated, 5*time.Second) {
		t.Fatal("không khôi phục được 2x")
	}
	if n := countBlocks(t, base); n != 14 {
		t.Fatalf("sau phục hồi có %d block", n)
	}
	// Mất thêm một node nữa: vẫn đọc được nhờ bản sao vừa tạo
	if err := os.RemoveAll(filepath.Join(base, "DataNode_1")); err != nil {
		t.Fatal(err)
	}
	fresh := NewClient("B", s.Addr, time.Hour)
	open(t, fresh)
	read(t, fresh, fh, data)
}

func TestOverwriteFreesOldChunks(t *testing.T) {
	s, base := setup(t)
	c := NewClient("A", s.Addr, time.Hour)
	write(t, c, strings.Repeat("x", 100))
	write(t, c, "short")
	if n := countBlocks(t, base); n != 2 {
		t.Fatalf("còn %d block, want 2", n)
	}
}
