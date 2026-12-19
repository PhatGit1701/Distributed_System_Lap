package main

import (
	"fmt"
	"sync"
)

const NumProcs = 3

type VectorClock [NumProcs]int

// Leq kiểm tra v <= other (mọi phần tử v[i] <= other[i])
func (v VectorClock) Leq(other VectorClock) bool {
	for i := 0; i < NumProcs; i++ {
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

type Message struct {
	From    int
	Lamport int
	Vector  VectorClock
}

// Observer ghi log và tự động phát hiện sự kiện đồng thời (conflict ||) giữa các tiến trình
type Observer struct {
	mu     sync.Mutex
	latest map[int]VectorClock
	logs   []string
}

func NewObserver() *Observer {
	return &Observer{latest: make(map[int]VectorClock)}
}

func (o *Observer) Record(pid int, action string, lamport int, vc VectorClock) {
	o.mu.Lock()
	defer o.mu.Unlock()

	line := fmt.Sprintf("[P%d] %-14s | Lamport: %d | Vector: [%d, %d, %d]",
		pid, action, lamport, vc[0], vc[1], vc[2])
	fmt.Println(line)
	o.logs = append(o.logs, line)

	for otherID := 0; otherID < NumProcs; otherID++ {
		if otherID == pid {
			continue
		}
		if otherVC, ok := o.latest[otherID]; ok && vc.IsConcurrent(otherVC) {
			cline := fmt.Sprintf("[P%d] CONFLICT DETECTED with P%d! Vector [%d,%d,%d] || [%d,%d,%d]",
				pid, otherID, vc[0], vc[1], vc[2], otherVC[0], otherVC[1], otherVC[2])
			fmt.Println(cline)
			o.logs = append(o.logs, cline)
		}
	}
	o.latest[pid] = vc
}

type Process struct {
	ID      int
	Lamport int
	Vector  VectorClock
	Inbox   chan Message // Hàng đợi truyền thông điệp an toàn giữa các goroutine
	Obs     *Observer
}

func (p *Process) LocalEvent() {
	p.Lamport++
	p.Vector[p.ID]++
	p.Obs.Record(p.ID, "LOCAL EVENT", p.Lamport, p.Vector)
}

func (p *Process) Send(target *Process) {
	p.Lamport++
	p.Vector[p.ID]++
	msg := Message{From: p.ID, Lamport: p.Lamport, Vector: p.Vector}
	p.Obs.Record(p.ID, fmt.Sprintf("SEND MSG to P%d", target.ID), p.Lamport, p.Vector)
	target.Inbox <- msg
}

func (p *Process) Receive() {
	msg := <-p.Inbox
	if msg.Lamport > p.Lamport {
		p.Lamport = msg.Lamport
	}
	p.Lamport++
	for i := 0; i < NumProcs; i++ {
		if msg.Vector[i] > p.Vector[i] {
			p.Vector[i] = msg.Vector[i]
		}
	}
	p.Vector[p.ID]++
	p.Obs.Record(p.ID, fmt.Sprintf("RECV MSG fr P%d", msg.From), p.Lamport, p.Vector)
}

func runSimulation() []string {
	obs := NewObserver()
	procs := make([]*Process, NumProcs)
	for i := 0; i < NumProcs; i++ {
		procs[i] = &Process{ID: i, Inbox: make(chan Message, 4), Obs: obs}
	}

	p0Done := make(chan struct{})
	p1Done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(3)

	// Worker P0: sự kiện cục bộ rồi gửi tin sang P1
	go func() {
		defer wg.Done()
		procs[0].LocalEvent()
		procs[0].Send(procs[1])
		close(p0Done)
	}()

	// Worker P1: nhận tin từ P0 qua channel queue
	go func() {
		defer wg.Done()
		<-p0Done
		procs[1].Receive()
		close(p1Done)
	}()

	// Worker P2: chạy sự kiện độc lập (không nhận tin từ P0/P1 -> xảy ra đồng thời ||)
	go func() {
		defer wg.Done()
		<-p1Done
		procs[2].LocalEvent()
	}()

	wg.Wait()
	return obs.logs
}

func main() {
	fmt.Println("=== LAB 03: LOGICAL CLOCK SIMULATOR (LAMPORT & VECTOR CLOCKS) ===")
	runSimulation()
}
