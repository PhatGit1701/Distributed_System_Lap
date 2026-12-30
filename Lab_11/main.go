package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

//go:embed openapi.yaml
var openAPISpec []byte

// Khóa mẫu cho bài lab; đặt biến môi trường JWT_SECRET khi chạy thật
var jwtSecret = func() []byte {
	if s := os.Getenv("JWT_SECRET"); s != "" {
		return []byte(s)
	}
	return []byte("distributed-systems-lab11-secret")
}()

// ============================================================================
// 1. JWT HS256: header.payload.signature
// ============================================================================

type Claims struct {
	Sub string `json:"sub"`
	Exp int64  `json:"exp"`
}

func jwtSignature(unsigned string) string {
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(unsigned))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func signJWT(sub string, ttl time.Duration) string {
	payload, _ := json.Marshal(Claims{Sub: sub, Exp: time.Now().Add(ttl).Unix()})
	unsigned := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." +
		base64.RawURLEncoding.EncodeToString(payload)
	return unsigned + "." + jwtSignature(unsigned)
}

func verifyJWT(authHeader string) (Claims, error) {
	var c Claims
	token, ok := strings.CutPrefix(authHeader, "Bearer ")
	if !ok {
		return c, errors.New("missing Bearer token")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 || !hmac.Equal([]byte(jwtSignature(parts[0]+"."+parts[1])), []byte(parts[2])) {
		return c, errors.New("invalid token signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(payload, &c) != nil {
		return c, errors.New("malformed token")
	}
	if time.Now().Unix() >= c.Exp {
		return c, errors.New("token expired")
	}
	return c, nil
}

// jwtFilter chạy trước mọi handler trong nhóm /api/v1
func jwtFilter(c *gin.Context) {
	claims, err := verifyJWT(c.GetHeader("Authorization"))
	if err != nil {
		c.Header("WWW-Authenticate", "Bearer")
		abort(c, http.StatusUnauthorized, err.Error())
		return
	}
	c.Set("sub", claims.Sub)
	c.Next()
}

// ============================================================================
// 2. RESOURCE + STATE MACHINE + HATEOAS
// ============================================================================

type Link struct {
	Href   string `json:"href"`
	Method string `json:"method"`
}

type Order struct {
	ID     int             `json:"id"`
	Item   string          `json:"item"`
	Amount float64         `json:"amount"`
	Status string          `json:"status"` // CREATED, PAID, SHIPPED, CANCELLED
	Links  map[string]Link `json:"_links"`
}

type OrderInput struct {
	Item   string  `json:"item" binding:"required"`
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// transitions là bảng DUY NHẤT định nghĩa chuyển trạng thái: action -> {từ, sang}.
// Cả handler lẫn _links đều đọc bảng này nên link hiển thị luôn khớp với hành vi thật.
var transitions = map[string]struct{ From, To string }{
	"pay":    {"CREATED", "PAID"},
	"cancel": {"CREATED", "CANCELLED"},
	"ship":   {"PAID", "SHIPPED"},
}

func (o Order) editable() bool  { return o.Status == "CREATED" }
func (o Order) deletable() bool { return o.Status == "CREATED" || o.Status == "CANCELLED" }

func (o Order) withLinks() Order {
	base := fmt.Sprintf("/api/v1/orders/%d", o.ID)
	o.Links = map[string]Link{"self": {base, "GET"}}
	for action, t := range transitions {
		if t.From == o.Status {
			o.Links[action] = Link{base + "/" + action, "POST"}
		}
	}
	if o.editable() {
		o.Links["update"] = Link{base, "PUT"}
	}
	if o.deletable() {
		o.Links["delete"] = Link{base, "DELETE"}
	}
	return o
}

func (o Order) linkNames() string {
	var names []string
	for k := range o.withLinks().Links {
		names = append(names, k)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

// ============================================================================
// 3. REST SERVICE
// ============================================================================

type OrderService struct {
	mu     sync.Mutex
	nextID int
	orders map[int]Order
}

func NewOrderService() *OrderService {
	return &OrderService{nextID: 102, orders: map[int]Order{
		101: {ID: 101, Item: "Distributed Systems Textbook", Amount: 45, Status: "CREATED"},
	}}
}

func abort(c *gin.Context, code int, msg string) {
	c.Set("note", msg)
	c.AbortWithStatusJSON(code, gin.H{"error": msg})
}

func respond(c *gin.Context, code int, note string, body any) {
	c.Set("note", note)
	c.JSON(code, body)
}

// traceLog in trace dạng: [HTTP GET /api/v1/orders/102] -> 200 OK | ...
func traceLog(c *gin.Context) {
	c.Next()
	code := c.Writer.Status()
	fmt.Printf("[HTTP %s %s] -> %d %s | %s\n", c.Request.Method, c.Request.URL.Path, code, http.StatusText(code), c.GetString("note"))
}

func (s *OrderService) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(traceLog, gin.Recovery())
	r.NoRoute(func(c *gin.Context) { abort(c, http.StatusNotFound, "no such resource") })
	r.NoMethod(func(c *gin.Context) { abort(c, http.StatusMethodNotAllowed, "method not allowed") })

	r.GET("/openapi.yaml", func(c *gin.Context) { c.Data(http.StatusOK, "application/yaml", openAPISpec) })

	orders := r.Group("/api/v1/orders", jwtFilter)
	orders.GET("", s.list)
	orders.POST("", s.create)
	orders.GET("/:id", s.withOrder(s.get))
	orders.PUT("/:id", s.withOrder(s.update))
	orders.DELETE("/:id", s.withOrder(s.remove))
	for action := range transitions {
		orders.POST("/:id/"+action, s.withOrder(s.transition(action)))
	}
	return r
}

// withOrder lo phần chung của mọi route /:id: 400 nếu id sai dạng, 404 nếu không có, và giữ khóa.
func (s *OrderService) withOrder(h func(*gin.Context, Order)) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			abort(c, http.StatusBadRequest, "invalid order id")
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		o, ok := s.orders[id]
		if !ok {
			abort(c, http.StatusNotFound, "order not found")
			return
		}
		h(c, o)
	}
}

func readInput(c *gin.Context) (OrderInput, bool) {
	var in OrderInput
	if err := c.ShouldBindJSON(&in); err != nil || strings.TrimSpace(in.Item) == "" {
		abort(c, http.StatusBadRequest, "item is required and amount must be > 0")
		return in, false
	}
	return in, true
}

func (s *OrderService) list(c *gin.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Order{}
	for _, o := range s.orders {
		out = append(out, o.withLinks())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	respond(c, http.StatusOK, fmt.Sprintf("%d orders", len(out)), out)
}

func (s *OrderService) create(c *gin.Context) {
	in, ok := readInput(c)
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	o := Order{ID: s.nextID, Item: in.Item, Amount: in.Amount, Status: "CREATED"}
	s.nextID++
	s.orders[o.ID] = o
	c.Header("Location", fmt.Sprintf("/api/v1/orders/%d", o.ID))
	respond(c, http.StatusCreated, fmt.Sprintf("Order #%d created by %s", o.ID, c.GetString("sub")), o.withLinks())
}

func (s *OrderService) get(c *gin.Context, o Order) {
	respond(c, http.StatusOK, "Payload + HATEOAS _links returned ("+o.linkNames()+")", o.withLinks())
}

func (s *OrderService) update(c *gin.Context, o Order) {
	in, ok := readInput(c)
	if !ok {
		return
	}
	if !o.editable() {
		abort(c, http.StatusConflict, "Cannot modify "+strings.ToLower(o.Status)+" order")
		return
	}
	o.Item, o.Amount = in.Item, in.Amount
	s.orders[o.ID] = o
	respond(c, http.StatusOK, "Order updated", o.withLinks())
}

func (s *OrderService) remove(c *gin.Context, o Order) {
	if !o.deletable() {
		abort(c, http.StatusConflict, "Cannot delete "+strings.ToLower(o.Status)+" order")
		return
	}
	delete(s.orders, o.ID)
	respond(c, http.StatusOK, "Order deleted", gin.H{"deleted": o.ID})
}

func (s *OrderService) transition(action string) func(*gin.Context, Order) {
	return func(c *gin.Context, o Order) {
		t := transitions[action]
		if o.Status != t.From {
			abort(c, http.StatusConflict, fmt.Sprintf("Cannot %s a %s order", action, strings.ToLower(o.Status)))
			return
		}
		o.Status = t.To
		s.orders[o.ID] = o
		respond(c, http.StatusOK, "JWT Validated | State Updated to "+o.Status, o.withLinks())
	}
}

// ============================================================================
// 4. DEMO CLIENT + SERVER MODE
// ============================================================================

func request(base, method, path, token, body string) (int, []byte) {
	req, err := http.NewRequest(method, base+path, bytes.NewBufferString(body))
	if err != nil {
		panic(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	return resp.StatusCode, b
}

func runDemo() {
	srv := httptest.NewServer(NewOrderService().Router())
	defer srv.Close()
	jwt := signJWT("alice", time.Hour)
	do := func(method, path, token, body string, show bool) {
		if _, b := request(srv.URL, method, path, token, body); show {
			fmt.Printf("    %s\n", b)
		}
	}
	const o = "/api/v1/orders"

	fmt.Println("\n--- 1. JWT FILTER ---")
	do("GET", o+"/101", "", "", false)
	do("GET", o+"/101", jwt+"x", "", false)
	do("GET", o+"/101", signJWT("alice", -time.Minute), "", false)

	fmt.Println("\n--- 2. CRUD + STATUS CODES ---")
	do("POST", o, jwt, `{"item":"Cloud Server Instance","amount":199}`, true)
	do("POST", o, jwt, `{"item":"","amount":-1}`, false)
	do("PUT", o+"/102", jwt, `{"item":"Cloud Server Instance (8 vCPU)","amount":249}`, false)
	do("GET", o+"/999", jwt, "", false)
	do("PATCH", o+"/102", jwt, "", false)

	fmt.Println("\n--- 3. HATEOAS STATE TRANSITIONS ---")
	do("GET", o+"/102", jwt, "", true)
	do("POST", o+"/102/ship", jwt, "", false)
	do("POST", o+"/102/pay", jwt, "", true)
	do("DELETE", o+"/102", jwt, "", false)
	do("POST", o+"/102/ship", jwt, "", true)
	do("POST", o+"/101/cancel", jwt, "", false)
	do("DELETE", o+"/101", jwt, "", false)

	fmt.Println("\n--- 4. OPENAPI ---")
	do("GET", "/openapi.yaml", "", "", false)
}

func main() {
	fmt.Println("=== LAB 11: RESTFUL ORDER SERVICE (GIN + JWT + HATEOAS + OPENAPI 3.0) ===")
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		const addr = "127.0.0.1:8081"
		fmt.Printf("Listening on http://%s | spec: http://%s/openapi.yaml\n", addr, addr)
		fmt.Printf("Token dùng thử (1 giờ):\n%s\n", signJWT("alice", time.Hour))
		if err := NewOrderService().Router().Run(addr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	runDemo()
}
