package main

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
)

// ============================================================================
// 1. QUORUM VALIDATOR: hai bất đẳng thức của Gifford
// ============================================================================

type Config struct {
	Name      string
	N, NR, NW int
}

var (
	ErrReadWriteOverlap  = errors.New("fails Rule 1: NR + NW <= N -> read quorum may miss the latest write")
	ErrWriteWriteOverlap = errors.New("fails Rule 2: NW <= N/2 -> two writes may succeed on disjoint quorums")
	ErrRange             = errors.New("NR and NW must be between 1 and N")
	ErrNoQuorum          = errors.New("not enough live replicas for quorum")
)

// Validate trả về mọi luật bị vi phạm. Dùng 2*NW > N thay cho NW > N/2 để tránh sai do chia nguyên:
// với N=5, NW=2 thì N/2 = 2 nên phải so 4 > 5 mới ra kết quả đúng.
func (c Config) Validate() error {
	if c.N < 1 || c.NR < 1 || c.NW < 1 || c.NR > c.N || c.NW > c.N {
		return ErrRange
	}
	var errs []error
	if c.NR+c.NW <= c.N {
		errs = append(errs, ErrReadWriteOverlap)
	}
	if 2*c.NW <= c.N {
		errs = append(errs, ErrWriteWriteOverlap)
	}
	return errors.Join(errs...)
}

// ============================================================================
// 2. REPLICA + KEY-VALUE STORE
// ============================================================================

type Versioned struct {
	Value   string
	Version int
}

type Replica struct {
	Name string
	Up   bool
	data map[string]Versioned
}

type Store struct {
	cfg      Config
	replicas []*Replica
	rng      *rand.Rand
	Messages int  // tổng số replica đã liên lạc, để so chi phí giữa các cấu hình
	Trace    bool // in từng bước ra console
}

// NewStore chỉ nhận cấu hình hợp lệ
func NewStore(cfg Config, seed int64) (*Store, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return newStoreUnchecked(cfg, seed), nil
}

// newStoreUnchecked bỏ qua kiểm tra, chỉ để minh họa hậu quả của cấu hình sai
func newStoreUnchecked(cfg Config, seed int64) *Store {
	s := &Store{cfg: cfg, rng: rand.New(rand.NewSource(seed))}
	for i := 1; i <= cfg.N; i++ {
		s.replicas = append(s.replicas, &Replica{Name: fmt.Sprintf("S%d", i), Up: true, data: map[string]Versioned{}})
	}
	return s
}

func (s *Store) logf(format string, args ...any) {
	if s.Trace {
		fmt.Printf(format+"\n", args...)
	}
}

// SetUp bật/tắt các replica theo số thứ tự (1..N)
func (s *Store) SetUp(up bool, ids ...int) {
	for _, id := range ids {
		s.replicas[id-1].Up = up
	}
	s.logf("[SYSTEM] Replicas %v up=%v", ids, up)
}

// collect xin phiếu của `need` replica còn sống. prefer (nếu có) là thứ tự hỏi, ngược lại chọn ngẫu nhiên.
func (s *Store) collect(need int, prefer []int) ([]*Replica, error) {
	order := prefer
	if order == nil {
		for _, i := range s.rng.Perm(s.cfg.N) {
			order = append(order, i+1)
		}
	}
	var quorum []*Replica
	for _, id := range order {
		if r := s.replicas[id-1]; r.Up && len(quorum) < need {
			quorum = append(quorum, r)
		}
	}
	if len(quorum) < need {
		return nil, fmt.Errorf("%w: need %d, got %d", ErrNoQuorum, need, len(quorum))
	}
	s.Messages += need
	return quorum, nil
}

func names(rs []*Replica) string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Name)
	}
	return "{" + strings.Join(out, ",") + "}"
}

// Read hỏi NR replica rồi trả về bản có version cao nhất
func (s *Store) Read(key string, prefer ...int) (Versioned, error) {
	q, err := s.collect(s.cfg.NR, prefer)
	if err != nil {
		s.logf("[READ ] key=%s -> REJECTED (%v)", key, err)
		return Versioned{}, err
	}
	var best Versioned
	var seen []string
	for _, r := range q {
		v := r.data[key]
		seen = append(seen, fmt.Sprintf("%s:v%d", r.Name, v.Version))
		if v.Version > best.Version {
			best = v
		}
	}
	s.logf("[READ ] key=%s quorum=[%s] -> returns '%s' (v%d)", key, strings.Join(seen, " "), best.Value, best.Version)
	return best, nil
}

// Write xin đủ NW phiếu TRƯỚC khi ghi, nên khi thiếu quorum thì không replica nào bị ghi dở.
// Version mới = version lớn nhất trong write quorum + 1: đủ đúng vì Rule 2 bảo đảm
// write quorum này giao với write quorum trước đó.
func (s *Store) Write(key, value string, prefer ...int) (Versioned, error) {
	q, err := s.collect(s.cfg.NW, prefer)
	if err != nil {
		s.logf("[WRITE] key=%s val='%s' -> REJECTED (%v)", key, value, err)
		return Versioned{}, err
	}
	next := Versioned{Value: value}
	for _, r := range q {
		next.Version = max(next.Version, r.data[key].Version)
	}
	next.Version++
	for _, r := range q {
		r.data[key] = next
	}
	s.logf("[WRITE] key=%s val='%s' quorum=%s -> COMMITTED v%d", key, value, names(q), next.Version)
	return next, nil
}

// ============================================================================
// 3. TEST CASES
// ============================================================================

var configs = []Config{
	{"Read-Heavy  (ROWA)", 5, 1, 5},
	{"Read-Leaning", 5, 2, 4},
	{"Balanced / Write-Heavy", 5, 3, 3},
	{"INVALID (slide 38)", 5, 2, 2},
	{"INVALID Write-One", 5, 5, 1},
	{"INVALID Even split", 4, 3, 2},
}

func demoValidator() {
	fmt.Println("\n--- A. KIỂM TRA BẤT ĐẲNG THỨC GIFFORD ---")
	for _, c := range configs {
		err := c.Validate()
		verdict := "VALID"
		if err != nil {
			verdict = "REJECTED: " + strings.ReplaceAll(err.Error(), "\n", " & ")
		}
		fmt.Printf("%-23s N=%d NR=%d NW=%d | NR+NW=%d > %d? %-5v | 2*NW=%d > %d? %-5v | %s\n",
			c.Name, c.N, c.NR, c.NW, c.NR+c.NW, c.N, c.NR+c.NW > c.N, 2*c.NW, c.N, 2*c.NW > c.N, verdict)
	}
}

// runWorkload chạy ops thao tác với tỉ lệ đọc readPct, trả về số replica trung bình phải liên lạc mỗi thao tác
// và số lần đọc phải dữ liệu cũ.
func runWorkload(cfg Config, ops, readPct int, seed int64) (avgContacts float64, stale int) {
	s := newStoreUnchecked(cfg, seed)
	rng := rand.New(rand.NewSource(seed + 1))
	latest := ""
	for i := 0; i < ops; i++ {
		if rng.Intn(100) < readPct {
			if v, err := s.Read("k"); err == nil && v.Value != latest {
				stale++
			}
		} else {
			latest = fmt.Sprintf("v%d", i)
			if _, err := s.Write("k", latest); err != nil {
				panic(err)
			}
		}
	}
	return float64(s.Messages) / float64(ops), stale
}

func demoWorkloads() {
	const ops = 10000
	fmt.Printf("\n--- B. READ-HEAVY vs WRITE-HEAVY (%d thao tác, quorum chọn ngẫu nhiên) ---\n", ops)
	fmt.Printf("%-23s | %-32s | %-32s\n", "Cấu hình", "90% đọc: replica/op, đọc cũ", "90% ghi: replica/op, đọc cũ")
	for _, c := range configs[:4] {
		r, staleR := runWorkload(c, ops, 90, 1)
		w, staleW := runWorkload(c, ops, 10, 1)
		fmt.Printf("%-23s | %-32s | %-32s\n", fmt.Sprintf("NR=%d NW=%d", c.NR, c.NW),
			fmt.Sprintf("%.2f, stale=%d", r, staleR), fmt.Sprintf("%.2f, stale=%d", w, staleW))
	}
}

func demoOverlap() {
	fmt.Println("\n--- C. VÌ SAO CẦN GIAO NHAU: NR=3 NW=3 so với NR=2 NW=2 ---")
	good, err := NewStore(Config{"Balanced", 5, 3, 3}, 1)
	if err != nil {
		panic(err)
	}
	good.Trace = true
	good.Write("user1", "Alice", 1, 2, 3)
	good.Read("user1", 3, 4, 5) // chỉ chung S3 nhưng vẫn đủ

	fmt.Println("[SYSTEM] Bypass validator: NR=2 NW=2")
	bad := newStoreUnchecked(Config{"Invalid", 5, 2, 2}, 1)
	bad.Trace = true
	bad.Write("user1", "Alice", 1, 2)
	bad.Read("user1", 4, 5)         // vi phạm Rule 1 -> đọc rỗng
	bad.Write("user1", "Bob", 3, 4) // vi phạm Rule 2 -> cũng là v1: split-brain
	fmt.Println("[SYSTEM] Stale read + two different values both at v1 (split-brain).")
}

func demoCrash() {
	fmt.Println("\n--- D. CHỊU LỖI: đọc được khi sập <= N-NR node, ghi được khi sập <= N-NW node ---")
	for _, c := range configs[:3] {
		fmt.Printf("NR=%d NW=%d | ", c.NR, c.NW)
		for down := 0; down <= c.N; down++ {
			s, err := NewStore(c, 1)
			if err != nil {
				panic(err)
			}
			for i := 0; i < down; i++ {
				s.replicas[i].Up = false
			}
			_, errR := s.Read("k")
			_, errW := s.Write("k", "x")
			mark := map[bool]string{true: "ok", false: "--"}
			fmt.Printf("sập %d: R=%s W=%s | ", down, mark[errR == nil], mark[errW == nil])
		}
		fmt.Println()
	}

	fmt.Println("\nTrace NR=3 NW=3:")
	s, _ := NewStore(Config{"Balanced", 5, 3, 3}, 7)
	s.Trace = true
	s.Write("cart", "1 item", 1, 2, 3)
	s.SetUp(false, 1, 2)
	s.Read("cart")
	s.Write("cart", "2 items")
	s.SetUp(false, 3)
	s.Write("cart", "3 items")
	s.Read("cart")
	s.SetUp(true, 1, 2, 3)
	s.Read("cart", 1, 2, 3) // S1, S2 còn bản cũ v1 nhưng S3 giữ v2
}

func main() {
	fmt.Println("=== LAB 06: QUORUM-BASED KEY-VALUE STORE (GIFFORD'S VOTING RULES) ===")
	demoValidator()
	demoWorkloads()
	demoOverlap()
	demoCrash()
}
