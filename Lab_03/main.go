package main

import (
	"flag"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const NumProcs = 3

type VectorClock [NumProcs]int

func (v VectorClock) String() string { return fmt.Sprintf("[%d, %d, %d]", v[0], v[1], v[2]) }

// Leq kiểm tra v <= other (mọi phần tử v[i] <= other[i])
func (v VectorClock) Leq(other VectorClock) bool {
	for i := range v {
		if v[i] > other[i] {
			return false
		}
	}
	return true
}

// IsConcurrent kiểm tra quan hệ đồng thời (v || other): không bên nào <= bên kia
func (v VectorClock) IsConcurrent(other VectorClock) bool {
	return !v.Leq(other) && !other.Leq(v)
}

// Merge lấy max từng phần tử
func (v VectorClock) Merge(other VectorClock) VectorClock {
	for i := range v {
		v[i] = max(v[i], other[i])
	}
	return v
}

type Message struct {
	From    int
	Lamport int
	Vector  VectorClock
}

// Event được mỗi worker đẩy vào OUTPUT QUEUE; các worker không dùng chung biến nào.
type Event struct {
	PID     int
	Kind    string // LOCAL, SEND, RECV
	Peer    int    // SEND: đích, RECV: nguồn
	Lamport int
	Vector  VectorClock
	// Chỉ dùng cho RECV: đồng hồ của message và đồng hồ cục bộ ngay TRƯỚC khi merge
	MsgVector    VectorClock
	BeforeVector VectorClock
}

func (e Event) Conflict() bool {
	return e.Kind == "RECV" && e.MsgVector.IsConcurrent(e.BeforeVector)
}

type Process struct {
	ID      int
	Lamport int         // thanh ghi đồng hồ riêng của tiến trình
	Vector  VectorClock // thanh ghi đồng hồ riêng của tiến trình
	Inbox   chan Message
	Out     chan<- Event
}

// tick: sự kiện Local/Send -> L = L + 1, V[i] = V[i] + 1
func (p *Process) tick() {
	p.Lamport++
	p.Vector[p.ID]++
}

func (p *Process) LocalEvent() {
	p.tick()
	p.Out <- Event{PID: p.ID, Kind: "LOCAL", Lamport: p.Lamport, Vector: p.Vector}
}

func (p *Process) Send(target *Process) {
	p.tick()
	p.Out <- Event{PID: p.ID, Kind: "SEND", Peer: target.ID, Lamport: p.Lamport, Vector: p.Vector}
	target.Inbox <- Message{From: p.ID, Lamport: p.Lamport, Vector: p.Vector} // piggyback timestamp
}

// Receive: L = max(L, L_msg) + 1; V = max(V, V_msg) rồi V[i]++
func (p *Process) Receive(msg Message) {
	before := p.Vector
	p.Lamport = max(p.Lamport, msg.Lamport) + 1
	p.Vector = p.Vector.Merge(msg.Vector)
	p.Vector[p.ID]++
	p.Out <- Event{PID: p.ID, Kind: "RECV", Peer: msg.From, Lamport: p.Lamport, Vector: p.Vector,
		MsgVector: msg.Vector, BeforeVector: before}
}

func newSystem(inboxSize int) ([]*Process, chan Event) {
	out := make(chan Event, 64)
	procs := make([]*Process, NumProcs)
	for i := range procs {
		procs[i] = &Process{ID: i, Inbox: make(chan Message, inboxSize), Out: out}
	}
	return procs, out
}

// sink là DOWNSTREAM SINK: goroutine duy nhất đọc output queue, in log và ghi nhận conflict
func sink(out <-chan Event, compareLatest bool) (events []Event, conflicts int) {
	latest := map[int]VectorClock{}
	for e := range out {
		events = append(events, e)
		action := "LOCAL EVENT"
		switch e.Kind {
		case "SEND":
			action = fmt.Sprintf("SEND MSG to P%d", e.Peer)
		case "RECV":
			action = fmt.Sprintf("RECV MSG fr P%d", e.Peer)
		}
		fmt.Printf("[P%d] %-14s | Lamport: %2d | Vector: %s\n", e.PID, action, e.Lamport, e.Vector)

		if e.Conflict() {
			conflicts++
			fmt.Printf("[P%d] CONFLICT DETECTED with P%d! msg %s || local %s\n", e.PID, e.Peer, e.MsgVector, e.BeforeVector)
		}
		if compareLatest { // kịch bản mẫu trong slide: P2 không nhận tin nào nên so với sự kiện mới nhất của P1
			for q := 0; q < NumProcs; q++ {
				if v, ok := latest[q]; ok && q != e.PID && e.Vector.IsConcurrent(v) {
					conflicts++
					fmt.Printf("[P%d] CONFLICT DETECTED with P%d! Vector %s || %s\n", e.PID, q, e.Vector, v)
				}
			}
			latest[e.PID] = e.Vector
		}
	}
	return
}

// runSlideScenario tái hiện đúng trace mẫu của slide Lecture 03.
// Kênh turn chỉ sắp thứ tự kịch bản để log cố định, không mang giá trị đồng hồ.
func runSlideScenario() ([]Event, int) {
	procs, out := newSystem(1)
	turn := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(NumProcs)
	go func() { defer wg.Done(); procs[0].LocalEvent(); procs[0].Send(procs[1]) }()
	go func() { defer wg.Done(); procs[1].Receive(<-procs[1].Inbox); close(turn) }()
	go func() { defer wg.Done(); <-turn; procs[2].LocalEvent() }()
	go func() { wg.Wait(); close(out) }()
	return sink(out, true)
}

// runRandomSimulation: mỗi worker tự sinh ngẫu nhiên LOCAL / SEND / RECEIVE.
func runRandomSimulation(eventsPerProc int, seed int64) ([]Event, int) {
	// Inbox đủ lớn cho mọi message có thể có -> Send không bao giờ bị chặn -> không deadlock
	procs, out := newSystem(eventsPerProc * NumProcs)
	var generating, workers sync.WaitGroup
	generating.Add(NumProcs)
	workers.Add(NumProcs)

	for _, p := range procs {
		go func(p *Process) {
			defer workers.Done()
			rng := rand.New(rand.NewSource(seed + int64(p.ID)))
			for i := 0; i < eventsPerProc; i++ {
				time.Sleep(time.Duration(rng.Intn(4)) * time.Millisecond)
				switch rng.Intn(3) {
				case 0:
					p.LocalEvent()
				case 1:
					p.Send(procs[(p.ID+1+rng.Intn(NumProcs-1))%NumProcs])
				case 2:
					select {
					case msg := <-p.Inbox:
						p.Receive(msg)
					default: // hàng đợi đang rỗng thì làm việc cục bộ
						p.LocalEvent()
					}
				}
			}
			// Hết lượt sinh: chờ mọi worker ngừng gửi rồi nhận nốt message còn lại
			generating.Done()
			generating.Wait()
			for {
				select {
				case msg := <-p.Inbox:
					p.Receive(msg)
				default:
					return
				}
			}
		}(p)
	}
	go func() { workers.Wait(); close(out) }()
	return sink(out, false)
}

func main() {
	n := flag.Int("events", 6, "số sự kiện ngẫu nhiên mỗi tiến trình")
	seed := flag.Int64("seed", time.Now().UnixNano(), "seed cho bộ sinh ngẫu nhiên")
	flag.Parse()

	fmt.Println("=== LAB 03: LOGICAL CLOCK SIMULATOR (LAMPORT & VECTOR CLOCKS) ===")
	fmt.Println("\n--- A. KỊCH BẢN MẪU TRONG SLIDE ---")
	runSlideScenario()

	fmt.Printf("\n--- B. BỘ SINH SỰ KIỆN NGẪU NHIÊN (%d sự kiện/tiến trình, seed=%d) ---\n", *n, *seed)
	events, conflicts := runRandomSimulation(*n, *seed)
	fmt.Printf("[SYSTEM] Tổng %d sự kiện, phát hiện %d conflict đồng thời.\n", len(events), conflicts)
}
