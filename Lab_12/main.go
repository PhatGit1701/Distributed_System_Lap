package main

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const ChunkSize = 16 // Cắt mỗi chunk 16 byte để dễ quan sát nhân bản HDFS 2x

type ChunkMeta struct {
	ChunkID   string   `json:"chunk_id"`
	DataNodes []string `json:"datanodes"` // Tên các thư mục DataNode đang giữ bản sao
}

type FileInode struct {
	Path   string      `json:"path"`
	Handle string      `json:"handle"`
	MTime  int64       `json:"mtime"`
	Chunks []ChunkMeta `json:"chunks"`
}

type DFSRPC struct {
	Type   string `json:"type"` // CREATE_OR_WRITE, LOOKUP, GETATTR, READ
	Client string `json:"client"`
	Path   string `json:"path"`
	Handle string `json:"handle"`
	Data   string `json:"data"`
	MTime  int64  `json:"mtime"`
	OK     bool   `json:"ok"`
}

// DFSServer kết hợp VFS/NFS Metadata Server và HDFS NameNode quản lý nhân bản 2x trên các DataNode
type DFSServer struct {
	Addr          string
	BaseDir       string
	DataNodes     []string
	FailedNodes   map[string]bool
	mu            sync.Mutex
	clockTick     int64
	pathToHandle  map[string]string
	handleToInode map[string]*FileInode
	ln            net.Listener
}

func NewDFSServer(baseDir string) *DFSServer {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	dns := []string{"DataNode_1", "DataNode_2", "DataNode_3"}
	for _, dn := range dns {
		_ = os.MkdirAll(filepath.Join(baseDir, dn), 0755)
	}
	s := &DFSServer{
		Addr:          ln.Addr().String(),
		BaseDir:       baseDir,
		DataNodes:     dns,
		FailedNodes:   make(map[string]bool),
		clockTick:     17000000,
		pathToHandle:  make(map[string]string),
		handleToInode: make(map[string]*FileInode),
		ln:            ln,
	}
	go s.serve()
	return s
}

func (s *DFSServer) Close() { _ = s.ln.Close() }

func makeFileHandle(path string) string {
	h := sha1.Sum([]byte(path))
	return fmt.Sprintf("0x%X", h[:3])
}

func (s *DFSServer) aliveDataNodesLocked() []string {
	var out []string
	for _, dn := range s.DataNodes {
		if !s.FailedNodes[dn] {
			out = append(out, dn)
		}
	}
	return out
}

func (s *DFSServer) writeChunks2xLocked(handle, data string) []ChunkMeta {
	alive := s.aliveDataNodesLocked()
	var metas []ChunkMeta
	raw := []byte(data)
	idx := 0
	for off := 0; off < len(raw); off += ChunkSize {
		end := off + ChunkSize
		if end > len(raw) {
			end = len(raw)
		}
		chunkID := fmt.Sprintf("%s_chunk_%d", handle, idx)
		idx++

		// Chọn 2 DataNode còn sống để nhân bản 2x (HDFS Replication Factor = 2)
		targets := []string{alive[idx%len(alive)], alive[(idx+1)%len(alive)]}
		for _, dn := range targets {
			p := filepath.Join(s.BaseDir, dn, chunkID+".blk")
			_ = os.WriteFile(p, raw[off:end], 0644)
		}
		metas = append(metas, ChunkMeta{ChunkID: chunkID, DataNodes: targets})
	}
	return metas
}

func (s *DFSServer) readChunksLocked(inode *FileInode) string {
	var out []byte
	for _, cm := range inode.Chunks {
		for _, dn := range cm.DataNodes {
			if s.FailedNodes[dn] {
				continue
			}
			b, err := os.ReadFile(filepath.Join(s.BaseDir, dn, cm.ChunkID+".blk"))
			if err == nil {
				out = append(out, b...)
				break
			}
		}
	}
	return string(out)
}

// FailDataNodeAndRecover giả lập 1 DataNode bị hỏng và tự động nhân bản lại lên DataNode còn sống để khôi phục 2x
func (s *DFSServer) FailDataNodeAndRecover(failedNode string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.FailedNodes[failedNode] = true
	repaired := 0

	for _, inode := range s.handleToInode {
		for i := range inode.Chunks {
			cm := &inode.Chunks[i]
			var healthy []string
			for _, dn := range cm.DataNodes {
				if !s.FailedNodes[dn] {
					healthy = append(healthy, dn)
				}
			}
			// Nếu số bản sao sống < 2 -> copy chunk sang DataNode khỏe mạnh khác
			if len(healthy) < 2 && len(healthy) > 0 {
				srcDN := healthy[0]
				raw, _ := os.ReadFile(filepath.Join(s.BaseDir, srcDN, cm.ChunkID+".blk"))
				for _, cand := range s.aliveDataNodesLocked() {
					if cand != srcDN {
						_ = os.WriteFile(filepath.Join(s.BaseDir, cand, cm.ChunkID+".blk"), raw, 0644)
						healthy = append(healthy, cand)
						repaired++
						fmt.Printf("[HDFS_MASTER] %s failed! Re-replicating %s from %s -> %s (2x restored).\n",
							failedNode, cm.ChunkID, srcDN, cand)
						break
					}
				}
				cm.DataNodes = healthy
			}
		}
	}
	return repaired
}

func (s *DFSServer) serve() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req DFSRPC
			if json.NewDecoder(c).Decode(&req) != nil {
				return
			}
			s.mu.Lock()
			defer s.mu.Unlock()

			switch req.Type {
			case "CREATE_OR_WRITE":
				fh, ok := s.pathToHandle[req.Path]
				if !ok {
					fh = req.Handle
					if fh == "" {
						fh = makeFileHandle(req.Path)
					}
					s.pathToHandle[req.Path] = fh
				}
				s.clockTick += 50
				chunks := s.writeChunks2xLocked(fh, req.Data)
				s.handleToInode[fh] = &FileInode{Path: req.Path, Handle: fh, MTime: s.clockTick, Chunks: chunks}
				_ = json.NewEncoder(c).Encode(DFSRPC{Handle: fh, MTime: s.clockTick, OK: true})

			case "LOOKUP":
				fh, ok := s.pathToHandle[req.Path]
				_ = json.NewEncoder(c).Encode(DFSRPC{Handle: fh, OK: ok})

			case "GETATTR":
				in, ok := s.handleToInode[req.Handle]
				if !ok {
					_ = json.NewEncoder(c).Encode(DFSRPC{OK: false})
					return
				}
				_ = json.NewEncoder(c).Encode(DFSRPC{MTime: in.MTime, OK: true})

			case "READ":
				in, ok := s.handleToInode[req.Handle]
				if !ok {
					_ = json.NewEncoder(c).Encode(DFSRPC{OK: false})
					return
				}
				_ = json.NewEncoder(c).Encode(DFSRPC{Data: s.readChunksLocked(in), MTime: in.MTime, OK: true})
			}
		}(conn)
	}
}

func callDFS(addr string, req DFSRPC) DFSRPC {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	_ = json.NewEncoder(conn).Encode(req)
	var resp DFSRPC
	_ = json.NewDecoder(conn).Decode(&resp)
	return resp
}

// --- NFS CLIENT VỚI CLOSE-TO-OPEN CACHE & MTIME TTL VALIDATION ---

type CacheEntry struct {
	Data      string
	MTime     int64
	ExpiresAt time.Time
}

type NFSClient struct {
	Name       string
	ServerAddr string
	TTL        time.Duration
	Cache      map[string]CacheEntry
}

func NewNFSClient(name, srvAddr string, ttl time.Duration) *NFSClient {
	return &NFSClient{Name: name, ServerAddr: srvAddr, TTL: ttl, Cache: make(map[string]CacheEntry)}
}

func (c *NFSClient) Lookup(path string) string {
	resp := callDFS(c.ServerAddr, DFSRPC{Type: "LOOKUP", Client: c.Name, Path: path})
	fmt.Printf("[%s] LOOKUP path='%s' -> Obtained FileHandle %s.\n", c.Name, path, resp.Handle)
	return resp.Handle
}

func (c *NFSClient) WriteAndClose(path, handle, data string) {
	resp := callDFS(c.ServerAddr, DFSRPC{Type: "CREATE_OR_WRITE", Client: c.Name, Path: path, Handle: handle, Data: data})
	c.Cache[resp.Handle] = CacheEntry{Data: data, MTime: resp.MTime, ExpiresAt: time.Now().Add(c.TTL)}
	fmt.Printf("[%s] WRITE & CLOSE FileHandle %s -> Flushed to Server (mtime=%d, 2x HDFS chunks).\n",
		c.Name, resp.Handle, resp.MTime)
}

func (c *NFSClient) OpenAndRead(handle string) string {
	if ce, ok := c.Cache[handle]; ok {
		if time.Now().Before(ce.ExpiresAt) {
			fmt.Printf("[%s] READ %s -> TTL valid, served directly from local cache.\n", c.Name, handle)
			return ce.Data
		}
		// Hết hạn TTL -> Gửi GETATTR kiểm tra mtime trên Server
		attr := callDFS(c.ServerAddr, DFSRPC{Type: "GETATTR", Client: c.Name, Handle: handle})
		if attr.MTime == ce.MTime {
			ce.ExpiresAt = time.Now().Add(c.TTL)
			c.Cache[handle] = ce
			return ce.Data
		}
		fmt.Printf("[%s] READ %s -> TTL expired & mtime changed (%d != %d). Local cache INVALIDATED!\n",
			c.Name, handle, attr.MTime, ce.MTime)
	}

	resp := callDFS(c.ServerAddr, DFSRPC{Type: "READ", Client: c.Name, Handle: handle})
	c.Cache[handle] = CacheEntry{Data: resp.Data, MTime: resp.MTime, ExpiresAt: time.Now().Add(c.TTL)}
	fmt.Printf("[%s] OPEN/READ %s -> Fetched fresh data (mtime=%d): %q\n", c.Name, handle, resp.MTime, resp.Data)
	return resp.Data
}

func runDFSDemo(baseDir string) (freshRead string, repairedChunks int, postFailRead string) {
	srv := NewDFSServer(baseDir)
	defer srv.Close()

	c1 := NewNFSClient("CLIENT_1", srv.Addr, 40*time.Millisecond)
	c2 := NewNFSClient("CLIENT_2", srv.Addr, 40*time.Millisecond)
	c3 := NewNFSClient("CLIENT_3", srv.Addr, 40*time.Millisecond)

	// 1. Khởi tạo file trên VFS/HDFS (cắt thành nhiều chunk 16 byte, nhân bản 2x)
	c1.WriteAndClose("/docs/file.txt", "", "Version-1: Distributed File System Lab")

	// 2. CLIENT_1 tra cứu VFS lấy FileHandle và đọc vào cache
	fh := c1.Lookup("/docs/file.txt")
	_ = c1.OpenAndRead(fh)

	// 3. CLIENT_2 ghi đè nội dung mới và đóng file (Close-to-Open đẩy mtime mới lên Server)
	c2.WriteAndClose("/docs/file.txt", fh, "Version-2: Updated by CLIENT_2 via NFS!")

	// 4. Đợi TTL cache của CLIENT_1 hết hạn -> CLIENT_1 đọc lại sẽ thấy mtime đổi, hủy cache cũ và tải bản mới
	time.Sleep(60 * time.Millisecond)
	freshRead = c1.OpenAndRead(fh)

	// 5. Giả lập DataNode_2 bị sập -> HDFS Master tự động nhân bản bù sang DataNode khác, CLIENT_3 vẫn đọc bình thường
	repairedChunks = srv.FailDataNodeAndRecover("DataNode_2")
	postFailRead = c3.OpenAndRead(fh)
	return
}

func main() {
	fmt.Println("=== LAB 12: DISTRIBUTED FILE SYSTEM (NFS + HDFS 2X REPLICATION) ===")
	tmp, _ := os.MkdirTemp("", "dfs-lab12-*")
	defer os.RemoveAll(tmp)
	runDFSDemo(tmp)
}
