package main

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"sync"
)

// M = 8 bit -> Vòng Chord 0..255 (dùng byte đầu của SHA-1 để dễ theo dõi trên console)
const M = 8
const RingSize = 1 << M // 256

func hashID(text string) int {
	sum := sha1.Sum([]byte(text))
	return int(sum[0])
}

// inInterval kiểm tra id nằm trong nửa khoảng (start, end] trên vòng tròn mod 256
func inInterval(id, start, end int, inclusiveEnd bool) bool {
	if start == end {
		return inclusiveEnd || id != start
	}
	if start < end {
		if inclusiveEnd {
			return id > start && id <= end
		}
		return id > start && id < end
	}
	// Trường hợp vòng qua mốc 0 (wrap-around)
	if inclusiveEnd {
		return id > start || id <= end
	}
	return id > start || id < end
}

type NodeInfo struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
	Addr string `json:"addr"`
}

type RPCMessage struct {
	Type     string   `json:"type"` // FIND_SUCCESSOR, PUT, GET
	TargetID int      `json:"target_id"`
	Key      string   `json:"key"`
	Value    string   `json:"value"`
	Hops     []string `json:"hops"`
	Result   NodeInfo `json:"result"`
	Found    bool     `json:"found"`
}

type ChordNode struct {
	Info    NodeInfo
	Fingers [M]NodeInfo // Finger[i] chịu trách nhiệm cho (ID + 2^i) mod 256
	Store   map[string]string
	mu      sync.RWMutex
	ln      net.Listener
}

func NewChordNode(name string) (*ChordNode, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	n := &ChordNode{
		Info:  NodeInfo{Name: name, ID: hashID(name), Addr: ln.Addr().String()},
		Store: make(map[string]string),
		ln:    ln,
	}
	go n.serve()
	return n, nil
}

func (n *ChordNode) Close() { _ = n.ln.Close() }

func (n *ChordNode) serve() {
	for {
		conn, err := n.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer c.Close()
			var req RPCMessage
			if json.NewDecoder(c).Decode(&req) != nil {
				return
			}
			resp := n.handleRPC(req)
			_ = json.NewEncoder(c).Encode(resp)
		}(conn)
	}
}

func callTCP(addr string, req RPCMessage) (RPCMessage, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return RPCMessage{}, err
	}
	defer conn.Close()
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return RPCMessage{}, err
	}
	var resp RPCMessage
	err = json.NewDecoder(conn).Decode(&resp)
	return resp, err
}

// closestPrecedingFinger tìm mục xa nhất trong Finger Table nằm trong (n.ID, targetID)
func (n *ChordNode) closestPrecedingFinger(targetID int) NodeInfo {
	for i := M - 1; i >= 0; i-- {
		f := n.Fingers[i]
		if inInterval(f.ID, n.Info.ID, targetID, false) {
			return f
		}
	}
	return n.Fingers[0]
}

func (n *ChordNode) handleRPC(req RPCMessage) RPCMessage {
	switch req.Type {
	case "FIND_SUCCESSOR":
		hops := append(req.Hops, fmt.Sprintf("%s(%d)", n.Info.Name, n.Info.ID))
		succ := n.Fingers[0]
		if inInterval(req.TargetID, n.Info.ID, succ.ID, true) {
			hops = append(hops, fmt.Sprintf("%s(%d)", succ.Name, succ.ID))
			return RPCMessage{Result: succ, Hops: hops, Found: true}
		}
		next := n.closestPrecedingFinger(req.TargetID)
		resp, _ := callTCP(next.Addr, RPCMessage{Type: "FIND_SUCCESSOR", TargetID: req.TargetID, Hops: hops})
		return resp

	case "PUT":
		n.mu.Lock()
		n.Store[req.Key] = req.Value
		n.mu.Unlock()
		return RPCMessage{Found: true}

	case "GET":
		n.mu.RLock()
		val, ok := n.Store[req.Key]
		n.mu.RUnlock()
		return RPCMessage{Value: val, Found: ok}
	}
	return RPCMessage{}
}

// BuildRing sắp xếp các node theo ID trên vòng 0..255 và tính Finger Table cho từng node
func BuildRing(nodes []*ChordNode) {
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Info.ID < nodes[j].Info.ID })
	findSucc := func(id int) NodeInfo {
		for _, nd := range nodes {
			if nd.Info.ID >= id {
				return nd.Info
			}
		}
		return nodes[0].Info
	}
	for _, nd := range nodes {
		for i := 0; i < M; i++ {
			start := (nd.Info.ID + (1 << i)) % RingSize
			nd.Fingers[i] = findSucc(start)
		}
	}
}

// RegisterService định tuyến O(log N) qua Chord để lưu tên dịch vụ -> địa chỉ vật lý
func RegisterService(entry *ChordNode, serviceName, endpoint string) (NodeInfo, []string) {
	keyID := hashID(serviceName)
	lookup, _ := callTCP(entry.Info.Addr, RPCMessage{Type: "FIND_SUCCESSOR", TargetID: keyID})
	_, _ = callTCP(lookup.Result.Addr, RPCMessage{Type: "PUT", Key: serviceName, Value: endpoint})
	return lookup.Result, lookup.Hops
}

// LookupService định tuyến O(log N) qua Chord để tìm địa chỉ vật lý hiện tại của dịch vụ
func LookupService(entry *ChordNode, serviceName string) (string, NodeInfo, []string) {
	keyID := hashID(serviceName)
	lookup, _ := callTCP(entry.Info.Addr, RPCMessage{Type: "FIND_SUCCESSOR", TargetID: keyID})
	getResp, _ := callTCP(lookup.Result.Addr, RPCMessage{Type: "GET", Key: serviceName})
	return getResp.Value, lookup.Result, lookup.Hops
}

func main() {
	fmt.Println("=== LAB 02: MINI CHORD DHT (TCP SOCKETS + SHA-1 FINGER TABLE) ===")
	names := []string{"Node-A", "Node-B", "Node-C", "Node-D"}
	var nodes []*ChordNode
	for _, name := range names {
		nd, err := NewChordNode(name)
		if err != nil {
			panic(err)
		}
		defer nd.Close()
		nodes = append(nodes, nd)
	}
	BuildRing(nodes)

	fmt.Println("\n[RING TOPOLOGY]")
	for _, nd := range nodes {
		fmt.Printf("  %-6s | ID=%3d | TCP=%s | Successor=%s(%d)\n",
			nd.Info.Name, nd.Info.ID, nd.Info.Addr, nd.Fingers[0].Name, nd.Fingers[0].ID)
	}

	service := "order-payment-service"
	fmt.Printf("\n[1] REGISTER '%s' (keyID=%d) từ %s:\n", service, hashID(service), nodes[0].Info.Name)
	owner, hops := RegisterService(nodes[0], service, "10.0.1.15:9000")
	fmt.Printf("  -> Lưu tại %s(%d) | Đường đi O(log N): %v\n", owner.Name, owner.ID, hops)

	fmt.Printf("\n[2] LOOKUP '%s' từ %s:\n", service, nodes[2].Info.Name)
	addr, _, hops2 := LookupService(nodes[2], service)
	fmt.Printf("  -> Kết quả endpoint = %s | Đường đi: %v\n", addr, hops2)

	fmt.Printf("\n[3] ĐỔI ĐỊA CHỈ IP/PORT (Location Transparency):\n")
	RegisterService(nodes[1], service, "10.0.2.88:9090")
	newAddr, _, _ := LookupService(nodes[0], service)
	fmt.Printf("  -> Tên logic '%s' giữ nguyên, tra cứu lại nhận địa chỉ mới: %s\n", service, newAddr)
}
