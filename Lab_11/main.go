package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
)

//go:embed openapi.yaml
var openAPISpec []byte

var jwtSecret = []byte("distributed-systems-lab11-secret")

// --- 1. JWT HS256 (KHÔNG DÙNG THƯ VIỆN NGOÀI) ---

func signJWT(sub string) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"sub":"%s","role":"user"}`, sub)))
	unsigned := header + "." + payload
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(unsigned))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return unsigned + "." + sig
}

func verifyJWT(authHeader string) bool {
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(authHeader, "Bearer "), ".")
	if len(parts) != 3 {
		return false
	}
	mac := hmac.New(sha256.New, jwtSecret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(parts[2]))
}

// --- 2. MÔ HÌNH RESOURCE & HATEOAS HYPERMEDIA LINKS ---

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

func attachHATEOAS(o Order) Order {
	base := fmt.Sprintf("/api/v1/orders/%d", o.ID)
	links := map[string]Link{"self": {Href: base, Method: "GET"}}
	switch o.Status {
	case "CREATED":
		links["pay"] = Link{Href: base + "/pay", Method: "POST"}
		links["cancel"] = Link{Href: base + "/cancel", Method: "POST"}
		links["delete"] = Link{Href: base, Method: "DELETE"}
	case "PAID":
		links["ship"] = Link{Href: base + "/ship", Method: "POST"}
	}
	o.Links = links
	return o
}

// --- 3. RESTFUL ORDER SERVICE ---

type OrderService struct {
	mu     sync.Mutex
	nextID int
	orders map[int]Order
}

func NewOrderService() *OrderService {
	s := &OrderService{nextID: 102, orders: make(map[int]Order)}
	s.orders[101] = Order{ID: 101, Item: "Distributed Systems Textbook", Amount: 45, Status: "CREATED"}
	return s
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *OrderService) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(openAPISpec)
	})

	mux.HandleFunc("/api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		if !verifyJWT(r.Header.Get("Authorization")) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing or invalid JWT Bearer token"})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()

		switch r.Method {
		case http.MethodGet:
			var list []Order
			for _, o := range s.orders {
				list = append(list, attachHATEOAS(o))
			}
			writeJSON(w, http.StatusOK, list)

		case http.MethodPost:
			var in struct {
				Item   string  `json:"item"`
				Amount float64 `json:"amount"`
			}
			if json.NewDecoder(r.Body).Decode(&in) != nil || strings.TrimSpace(in.Item) == "" || in.Amount <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid item or amount"})
				return
			}
			o := Order{ID: s.nextID, Item: in.Item, Amount: in.Amount, Status: "CREATED"}
			s.orders[o.ID] = o
			s.nextID++
			fmt.Printf("[HTTP POST /api/v1/orders] -> 201 Created | Order #%d (%s)\n", o.ID, o.Item)
			writeJSON(w, http.StatusCreated, attachHATEOAS(o))

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/orders/", func(w http.ResponseWriter, r *http.Request) {
		if !verifyJWT(r.Header.Get("Authorization")) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing or invalid JWT Bearer token"})
			return
		}
		tail := strings.TrimPrefix(r.URL.Path, "/api/v1/orders/")
		segs := strings.Split(tail, "/")
		id, err := strconv.Atoi(segs[0])
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order id"})
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()
		ord, exists := s.orders[id]
		if !exists {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "order not found"})
			return
		}

		// Các action chuyển trạng thái HATEOAS: /pay, /ship, /cancel
		if len(segs) == 2 && r.Method == http.MethodPost {
			action := segs[1]
			switch action {
			case "pay":
				if ord.Status != "CREATED" {
					writeJSON(w, http.StatusConflict, map[string]string{"error": "only CREATED orders can be paid"})
					return
				}
				ord.Status = "PAID"
			case "ship":
				if ord.Status != "PAID" {
					writeJSON(w, http.StatusConflict, map[string]string{"error": "only PAID orders can be shipped"})
					return
				}
				ord.Status = "SHIPPED"
			case "cancel":
				if ord.Status != "CREATED" {
					writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot cancel non-CREATED order"})
					return
				}
				ord.Status = "CANCELLED"
			default:
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown action"})
				return
			}
			s.orders[id] = ord
			fmt.Printf("[HTTP POST %s] -> 200 OK | JWT Validated | State Updated to %s.\n", r.URL.Path, ord.Status)
			writeJSON(w, http.StatusOK, attachHATEOAS(ord))
			return
		}

		// CRUD trực tiếp trên /api/v1/orders/{id}
		switch r.Method {
		case http.MethodGet:
			withLinks := attachHATEOAS(ord)
			fmt.Printf("[HTTP GET %s] -> 200 OK | Payload + HATEOAS _links=%v\n", r.URL.Path, keysOf(withLinks.Links))
			writeJSON(w, http.StatusOK, withLinks)

		case http.MethodPut:
			if ord.Status != "CREATED" {
				writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot modify order after payment"})
				return
			}
			var in struct {
				Item   string  `json:"item"`
				Amount float64 `json:"amount"`
			}
			if json.NewDecoder(r.Body).Decode(&in) != nil || in.Item == "" || in.Amount <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid update body"})
				return
			}
			ord.Item, ord.Amount = in.Item, in.Amount
			s.orders[id] = ord
			writeJSON(w, http.StatusOK, attachHATEOAS(ord))

		case http.MethodDelete:
			if ord.Status == "PAID" || ord.Status == "SHIPPED" {
				fmt.Printf("[HTTP DELETE %s] -> 409 Conflict | Cannot delete %s order.\n", r.URL.Path, ord.Status)
				writeJSON(w, http.StatusConflict, map[string]string{"error": "cannot delete paid or shipped order"})
				return
			}
			delete(s.orders, id)
			writeJSON(w, http.StatusOK, map[string]string{"deleted": strconv.Itoa(id)})
		}
	})

	return mux
}

func keysOf(m map[string]Link) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func doReq(client *http.Client, method, url, token, body string) (int, []byte) {
	req, _ := http.NewRequest(method, url, bytes.NewBufferString(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func runRESTDemo() (codeUnauth, codeCreate, codeGet, codePay, codeDelConflict int) {
	svc := NewOrderService()
	srv := httptest.NewServer(svc.Handler())
	defer srv.Close()
	cl := srv.Client()
	jwt := signJWT("alice")

	// 1. Gọi không có JWT -> 401 Unauthorized
	codeUnauth, _ = doReq(cl, "GET", srv.URL+"/api/v1/orders/101", "", "")
	fmt.Printf("[HTTP GET /api/v1/orders/101 (No Token)] -> %d Unauthorized\n", codeUnauth)

	// 2. Tạo Order #102 -> 201 Created
	codeCreate, _ = doReq(cl, "POST", srv.URL+"/api/v1/orders", jwt, `{"item":"Cloud Server Instance","amount":199}`)

	// 3. Đọc Order #102 -> 200 OK kèm HATEOAS _links (self, pay, cancel, delete)
	codeGet, body := doReq(cl, "GET", srv.URL+"/api/v1/orders/102", jwt, "")
	fmt.Printf("  Payload: %s", string(body))

	// 4. Thanh toán Order #102 -> 200 OK (State = PAID, _links đổi sang ship)
	codePay, bodyPaid := doReq(cl, "POST", srv.URL+"/api/v1/orders/102/pay", jwt, "")
	fmt.Printf("  Payload after Pay: %s", string(bodyPaid))

	// 5. Thử xóa Order đã PAID -> 409 Conflict
	codeDelConflict, _ = doReq(cl, "DELETE", srv.URL+"/api/v1/orders/102", jwt, "")
	return
}

func main() {
	fmt.Println("=== LAB 11: RESTFUL ORDER SERVICE (JWT + HATEOAS + OPENAPI 3.0) ===")
	runRESTDemo()
	fmt.Printf("[OPENAPI] Loaded openapi.yaml contract (%d bytes)\n", len(openAPISpec))
}
