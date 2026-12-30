package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed index.html
var indexHTML []byte

// Độ trễ mạng WAN giả lập (mặc định 1000ms)
var simulatedLatencyMs atomic.Int64

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ApiResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	LatencyMs int64  `json:"latencyMs"`
}

// validate kiểm tra dữ liệu phía Server (luôn bắt buộc để bảo mật)
func validate(req RegisterRequest) string {
	if len(strings.TrimSpace(req.Username)) < 3 {
		return "Username phải có ít nhất 3 ký tự"
	}
	if !strings.Contains(req.Email, "@") || !strings.Contains(req.Email, ".") {
		return "Email không đúng định dạng (ví dụ: alice@example.com)"
	}
	if len(req.Password) < 6 {
		return "Password phải có ít nhất 6 ký tự"
	}
	return ""
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()

	// 1. Trả giao diện Web demo
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})

	// 2. API đọc/cập nhật độ trễ WAN giả lập
	mux.HandleFunc("/api/latency", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var body struct {
				LatencyMs int64 `json:"latencyMs"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err == nil && body.LatencyMs >= 0 {
				simulatedLatencyMs.Store(body.LatencyMs)
				log.Printf("[CONFIG] WAN Latency = %d ms", body.LatencyMs)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int64{"latencyMs": simulatedLatencyMs.Load()})
	})

	// 3. API đăng ký có giả lập độ trễ mạng WAN
	mux.HandleFunc("/api/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		delay := simulatedLatencyMs.Load()
		time.Sleep(time.Duration(delay) * time.Millisecond)

		var req RegisterRequest
		_ = json.NewDecoder(r.Body).Decode(&req) // JSON hỏng -> các trường rỗng -> validate() trả 400

		w.Header().Set("Content-Type", "application/json")
		if errMsg := validate(req); errMsg != "" {
			log.Printf("[SERVER] REJECT (%dms WAN delay): %s", delay, errMsg)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ApiResponse{Success: false, Message: errMsg, LatencyMs: delay})
			return
		}

		log.Printf("[SERVER] ACCEPT (%dms WAN delay): user=%s", delay, req.Username)
		json.NewEncoder(w).Encode(ApiResponse{
			Success:   true,
			Message:   fmt.Sprintf("Đăng ký thành công cho %s!", req.Username),
			LatencyMs: delay,
		})
	})

	return mux
}

func main() {
	simulatedLatencyMs.Store(1000)
	addr := "127.0.0.1:8080"
	fmt.Println("=== LAB 01: LATENCY HIDING DEMO ===")
	fmt.Printf("Mở trình duyệt tại: http://%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, newMux()))
}
