package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

const (
	ChunkSize   = 16 // HDFS thật dùng 128 MB; 16 byte để dễ quan sát
	Replication = 2
)

// ============================================================================
// 1. HDFS MASTER: cắt chunk, nhân bản 2x, tự phục hồi khi DataNode hỏng
// ============================================================================

type Chunk struct {
	ID    int
	Nodes []string // các DataNode đang giữ bản sao
}

type HDFSMaster struct {
	baseDir string
	nodes   []string
	mu      sync.Mutex
	chunks  map[int]*Chunk
	nextID  int
	dead    map[string]bool
	stop    chan struct{}
}

func NewHDFSMaster(baseDir string, scanEvery time.Duration) (*HDFSMaster, error) {
	m := &HDFSMaster{baseDir: baseDir, nodes: []string{"DataNode_1", "DataNode_2", "DataNode_3"},
		chunks: map[int]*Chunk{}, nextID: 101, dead: map[string]bool{}, stop: make(chan struct{})}
	for _, n := range m.nodes {
		if err := os.MkdirAll(filepath.Join(baseDir, n), 0o755); err != nil {
			return nil, err
		}
	}
	go func() {
		t := time.NewTicker(scanEvery)
		defer t.Stop()
		for {
			select {
			case <-m.stop:
				return
			case <-t.C:
				m.scan()
			}
		}
	}()
	return m, nil
}

func (m *HDFSMaster) file(node string, id int) string {
	return filepath.Join(m.baseDir, node, fmt.Sprintf("chunk_%d.blk", id))
}

func (m *HDFSMaster) alive() (out []string) {
	for _, n := range m.nodes {
		if !m.dead[n] {
			out = append(out, n)
		}
	}
	return
}

// Store cắt dữ liệu thành chunk và ghi mỗi chunk lên 2 DataNode khác nhau
func (m *HDFSMaster) Store(data []byte) ([]int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	alive := m.alive()
	if len(alive) < Replication {
		return nil, errors.New("not enough DataNodes for 2x replication")
	}
	var ids []int
	for off := 0; off < len(data); off += ChunkSize {
		c := &Chunk{ID: m.nextID}
		m.nextID++
		part := data[off:min(off+ChunkSize, len(data))]
		for r := 0; r < Replication; r++ {
			node := alive[(c.ID+r)%len(alive)]
			if err := os.WriteFile(m.file(node, c.ID), part, 0o644); err != nil {
				return nil, err
			}
			c.Nodes = append(c.Nodes, node)
		}
		m.chunks[c.ID] = c
		ids = append(ids, c.ID)
	}
	return ids, nil
}

func (m *HDFSMaster) readChunk(c *Chunk) ([]byte, error) {
	for _, n := range c.Nodes {
		if b, err := os.ReadFile(m.file(n, c.ID)); err == nil {
			return b, nil // bản sao đầu hỏng thì tự chuyển sang bản thứ hai
		}
	}
	return nil, fmt.Errorf("chunk %d lost", c.ID)
}

func (m *HDFSMaster) Load(ids []int) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []byte
	for _, id := range ids {
		c, ok := m.chunks[id]
		if !ok {
			return nil, fmt.Errorf("chunk %d not found", id)
		}
		b, err := m.readChunk(c)
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}

// Free xóa các chunk của phiên bản file cũ
func (m *HDFSMaster) Free(ids []int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range ids {
		if c, ok := m.chunks[id]; ok {
			for _, n := range c.Nodes {
				_ = os.Remove(m.file(n, id))
			}
			delete(m.chunks, id)
		}
	}
}

// scan đóng vai trò heartbeat + block report: thư mục DataNode biến mất nghĩa là node đã hỏng,
// mọi chunk còn dưới 2 bản sao được chép sang node sống khác.
func (m *HDFSMaster) scan() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, n := range m.nodes {
		if _, err := os.Stat(filepath.Join(m.baseDir, n)); err != nil && !m.dead[n] {
			m.dead[n] = true
			fmt.Printf("[HDFS_MASTER] %s failed!\n", n)
		}
	}
	var ids []int
	for id := range m.chunks {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		c := m.chunks[id]
		var healthy []string
		for _, n := range c.Nodes {
			if !m.dead[n] {
				healthy = append(healthy, n)
			}
		}
		c.Nodes = healthy
		for _, target := range m.alive() {
			if len(c.Nodes) == 0 || len(c.Nodes) >= Replication {
				break
			}
			if target == c.Nodes[0] {
				continue
			}
			b, err := m.readChunk(c)
			if err != nil || os.WriteFile(m.file(target, id), b, 0o644) != nil {
				continue // lần quét sau thử lại
			}
			fmt.Printf("[HDFS_MASTER] Re-replicating Chunk %d from %s to %s (2x restored).\n", id, c.Nodes[0], target)
			c.Nodes = append(c.Nodes, target)
		}
	}
}

// FullyReplicated: mọi chunk có đủ 2 bản sao thật sự nằm trên đĩa
func (m *HDFSMaster) FullyReplicated() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, c := range m.chunks {
		onDisk := 0
		for _, n := range c.Nodes {
			if _, err := os.Stat(m.file(n, id)); err == nil {
				onDisk++
			}
		}
		if onDisk < Replication {
			return false
		}
	}
	return true
}

func (m *HDFSMaster) Placement() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := ""
	for id := 0; id < m.nextID; id++ {
		if c, ok := m.chunks[id]; ok {
			out += fmt.Sprintf(" chunk_%d=%v", id, c.Nodes)
		}
	}
	return out
}

// ============================================================================
// 2. NFS SERVER: VFS lookup table + file handle
// ============================================================================

type Inode struct {
	Number int
	Path   string
	MTime  int64
	Chunks []int
}

type RPC struct {
	Op     string `json:"op"` // LOOKUP, CREATE, GETATTR, READ, WRITE
	Client string `json:"client"`
	Path   string `json:"path,omitempty"`
	Handle string `json:"handle,omitempty"`
	Data   []byte `json:"data,omitempty"`
	MTime  int64  `json:"mtime,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Server struct {
	Addr     string
	HDFS     *HDFSMaster
	ln       net.Listener
	secret   []byte
	mu       sync.Mutex
	vfs      map[string]*Inode // đường dẫn -> inode
	byHandle map[string]*Inode // file handle -> inode
}

func NewServer(baseDir string) (*Server, error) {
	hdfs, err := NewHDFSMaster(baseDir, 50*time.Millisecond)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Server{Addr: ln.Addr().String(), HDFS: hdfs, ln: ln, secret: make([]byte, 32),
		vfs: map[string]*Inode{}, byHandle: map[string]*Inode{}}
	if _, err := rand.Read(s.secret); err != nil {
		return nil, err
	}
	go s.serve()
	return s, nil
}

func (s *Server) Close() { close(s.HDFS.stop); _ = s.ln.Close() }

// handleOf tạo file handle "đục": client không suy ra được inode hay tự chế handle từ đường dẫn
func (s *Server) handleOf(in *Inode) string {
	mac := hmac.New(sha256.New, s.secret)
	fmt.Fprintf(mac, "inode:%d", in.Number)
	return fmt.Sprintf("0x%X", mac.Sum(nil)[:8])
}

func (s *Server) handle(req RPC) RPC {
	s.mu.Lock()
	defer s.mu.Unlock()
	fail := func(msg string) RPC { return RPC{Error: msg} }

	switch req.Op {
	case "LOOKUP":
		in, ok := s.vfs[req.Path]
		if !ok {
			return fail("ENOENT")
		}
		return RPC{Handle: s.handleOf(in), MTime: in.MTime}
	case "CREATE":
		in, ok := s.vfs[req.Path]
		if !ok {
			in = &Inode{Number: len(s.vfs) + 1, Path: req.Path, MTime: time.Now().UnixMilli()}
			s.vfs[req.Path] = in
			s.byHandle[s.handleOf(in)] = in
		}
		return RPC{Handle: s.handleOf(in), MTime: in.MTime}
	}

	in, ok := s.byHandle[req.Handle] // các lệnh còn lại chỉ dùng handle, không cần đường dẫn
	if !ok {
		return fail("ESTALE")
	}
	switch req.Op {
	case "GETATTR":
		return RPC{Handle: req.Handle, MTime: in.MTime}
	case "READ":
		data, err := s.HDFS.Load(in.Chunks)
		if err != nil {
			return fail(err.Error())
		}
		return RPC{Handle: req.Handle, MTime: in.MTime, Data: data}
	case "WRITE":
		ids, err := s.HDFS.Store(req.Data) // ghi đủ chunk mới rồi mới thay phiên bản cũ
		if err != nil {
			return fail(err.Error())
		}
		s.HDFS.Free(in.Chunks)
		in.Chunks = ids
		in.MTime = max(time.Now().UnixMilli(), in.MTime+1) // luôn tăng dù 2 lần ghi trong cùng 1 ms
		return RPC{Handle: req.Handle, MTime: in.MTime}
	}
	return fail("EINVAL")
}

func (s *Server) serve() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req RPC
			if json.NewDecoder(c).Decode(&req) != nil {
				return
			}
			resp := s.handle(req)
			result := fmt.Sprintf("OK mtime=%d", resp.MTime)
			if resp.Error != "" {
				result = resp.Error
			}
			fmt.Printf("    [SERVER] RPC %s(%s%s) from %s -> %s\n", req.Op, req.Path, req.Handle, req.Client, result)
			_ = json.NewEncoder(c).Encode(resp)
		}(conn)
	}
}

// ============================================================================
// 3. NFS CLIENT: close-to-open + TTL
// ============================================================================

type cached struct {
	data      []byte
	hasData   bool
	mtime     int64
	checkedAt time.Time // lần cuối xác nhận mtime với server
	dirty     bool      // đã Write nhưng chưa Close
}

type Client struct {
	Name  string
	addr  string
	ttl   time.Duration
	cache map[string]*cached // theo file handle
}

func NewClient(name, addr string, ttl time.Duration) *Client {
	return &Client{Name: name, addr: addr, ttl: ttl, cache: map[string]*cached{}}
}

func (c *Client) call(req RPC) (RPC, error) {
	req.Client = c.Name
	conn, err := net.DialTimeout("tcp", c.addr, time.Second)
	if err != nil {
		return RPC{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return RPC{}, err
	}
	var resp RPC
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return RPC{}, err
	}
	if resp.Error != "" {
		return resp, errors.New(resp.Error)
	}
	return resp, nil
}

// revalidate hỏi GETATTR, mtime khác thì hủy cache
func (c *Client) revalidate(fh, why string) error {
	attr, err := c.call(RPC{Op: "GETATTR", Handle: fh})
	if err != nil {
		return err
	}
	e, ok := c.cache[fh]
	switch {
	case !ok || !e.hasData:
		c.cache[fh] = &cached{mtime: attr.MTime}
	case e.dirty: // đang có dữ liệu chưa đẩy lên server thì giữ nguyên, lần Close sau sẽ ghi (last writer wins)
	case e.mtime != attr.MTime:
		fmt.Printf("[%s] %s. Re-validated mtime (%d != %d). Local cache invalidated!\n", c.Name, why, attr.MTime, e.mtime)
		c.cache[fh] = &cached{mtime: attr.MTime}
	default:
		fmt.Printf("[%s] %s. Re-validated mtime (%d unchanged). Local cache still valid.\n", c.Name, why, attr.MTime)
	}
	c.cache[fh].checkedAt = time.Now()
	return nil
}

func (c *Client) Create(path string) (string, error) {
	r, err := c.call(RPC{Op: "CREATE", Path: path})
	if err != nil {
		return "", err
	}
	return r.Handle, c.revalidate(r.Handle, "CREATE")
}

// Open: LOOKUP lấy handle, rồi LUÔN hỏi GETATTR dù TTL còn hạn (nửa "open" của close-to-open)
func (c *Client) Open(path string) (string, error) {
	r, err := c.call(RPC{Op: "LOOKUP", Path: path})
	if err != nil {
		return "", err
	}
	fmt.Printf("[%s] LOOKUP path='%s' -> Obtained FileHandle %s\n", c.Name, path, r.Handle)
	if err := c.revalidate(r.Handle, "OPEN"); err != nil {
		return "", err
	}
	fmt.Printf("[%s] OPEN -> Fetched Attributes (mtime=%d). Cached locally.\n", c.Name, c.cache[r.Handle].mtime)
	return r.Handle, nil
}

// Read: TTL còn hạn -> đọc cache, 0 RPC; hết hạn -> kiểm tra mtime trước
func (c *Client) Read(fh string) (string, error) {
	e, ok := c.cache[fh]
	if !ok {
		return "", errors.New("file is not open")
	}
	if !e.dirty && time.Since(e.checkedAt) >= c.ttl {
		if err := c.revalidate(fh, "READ -> TTL expired"); err != nil {
			return "", err
		}
		e = c.cache[fh]
	}
	if e.hasData {
		fmt.Printf("[%s] READ -> served from local cache: %q\n", c.Name, e.data)
		return string(e.data), nil
	}
	r, err := c.call(RPC{Op: "READ", Handle: fh})
	if err != nil {
		return "", err
	}
	c.cache[fh] = &cached{data: r.Data, hasData: true, mtime: r.MTime, checkedAt: time.Now()}
	fmt.Printf("[%s] READ -> fetched from server (mtime=%d): %q\n", c.Name, r.MTime, r.Data)
	return string(r.Data), nil
}

// Write chỉ ghi vào cache cục bộ
func (c *Client) Write(fh, data string) error {
	e, ok := c.cache[fh]
	if !ok {
		return errors.New("file is not open")
	}
	e.data, e.hasData, e.dirty = []byte(data), true, true
	fmt.Printf("[%s] WRITE FileHandle %s -> buffered locally\n", c.Name, fh)
	return nil
}

// CloseFile đẩy dữ liệu bẩn lên server (nửa "close" của close-to-open)
func (c *Client) CloseFile(fh string) error {
	e, ok := c.cache[fh]
	if !ok || !e.dirty {
		return nil
	}
	r, err := c.call(RPC{Op: "WRITE", Handle: fh, Data: e.data})
	if err != nil {
		return err
	}
	e.dirty, e.mtime, e.checkedAt = false, r.MTime, time.Now()
	fmt.Printf("[%s] CLOSE -> Flushed, server file modified (mtime=%d)\n", c.Name, r.MTime)
	return nil
}

func waitFor(cond func() bool, timeout time.Duration) bool {
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if cond() {
			return true
		}
	}
	return false
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	fmt.Println("=== LAB 12: DISTRIBUTED FILE SYSTEM (NFS + HDFS 2X REPLICATION) ===")
	base := must(os.MkdirTemp("", "dfs-lab12-*"))
	defer os.RemoveAll(base)
	srv := must(NewServer(base))
	defer srv.Close()

	const path, ttl = "/docs/file.txt", 500 * time.Millisecond
	c1, c2, c3 := NewClient("CLIENT_1", srv.Addr, ttl), NewClient("CLIENT_2", srv.Addr, ttl), NewClient("CLIENT_3", srv.Addr, ttl)

	fmt.Println("\n--- 1. FILE HANDLE + VFS LOOKUP ---")
	fh := must(c1.Create(path))
	check(c1.Write(fh, "Version-1: Distributed File System Lab"))
	check(c1.CloseFile(fh))
	fmt.Println("[HDFS_MASTER] Placement:" + srv.HDFS.Placement())
	must(c3.Open(path))
	must(c3.Read(fh))

	fmt.Println("\n--- 2. TTL: CLIENT_1 vẫn thấy bản cũ cho tới khi TTL hết hạn ---")
	must(c1.Open(path))
	must(c2.Open(path))
	check(c2.Write(fh, "Version-2: Updated by CLIENT_2 via NFS"))
	check(c2.CloseFile(fh))
	must(c1.Read(fh))
	time.Sleep(ttl)
	must(c1.Read(fh))

	fmt.Println("\n--- 3. CLOSE-TO-OPEN: CLIENT_3 mở lại file thì thấy ngay bản mới ---")
	must(c3.Open(path))
	must(c3.Read(fh))

	fmt.Println("\n--- 4. HDFS: DataNode_2 hỏng ---")
	fmt.Println("[HDFS_MASTER] Placement:" + srv.HDFS.Placement())
	check(os.RemoveAll(filepath.Join(base, "DataNode_2")))
	if !waitFor(srv.HDFS.FullyReplicated, 5*time.Second) {
		panic("2x replication was not restored")
	}
	fmt.Println("[HDFS_MASTER] Placement:" + srv.HDFS.Placement())
	time.Sleep(ttl)
	c4 := NewClient("CLIENT_3", srv.Addr, ttl) // CLIENT_3 khởi động lại, cache trống
	must(c4.Open(path))
	must(c4.Read(fh))
}
