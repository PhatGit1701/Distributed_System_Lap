package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLatencyAndValidation(t *testing.T) {
	simulatedLatencyMs.Store(50)
	srv := httptest.NewServer(newMux())
	defer srv.Close()

	// 1. Payload sai định dạng email -> HTTP 400 sau khi chịu độ trễ WAN
	start := time.Now()
	resp, err := http.Post(srv.URL+"/api/register", "application/json",
		bytes.NewBufferString(`{"username":"alice","email":"bad-email","password":"123456"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	if time.Since(start) < 45*time.Millisecond {
		t.Fatalf("expected simulated WAN delay >= 45ms")
	}

	// 2. Payload hợp lệ -> HTTP 200 OK
	resp2, err := http.Post(srv.URL+"/api/register", "application/json",
		bytes.NewBufferString(`{"username":"alice","email":"alice@example.com","password":"123456"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp2.StatusCode)
	}
}

// Server là chốt kiểm tra cuối cùng: request giả mạo (bỏ qua JavaScript ở Client) vẫn phải bị từ chối.
func TestServerIsAuthoritative(t *testing.T) {
	simulatedLatencyMs.Store(0)
	srv := httptest.NewServer(newMux())
	defer srv.Close()

	for name, body := range map[string]string{
		"username ngắn": `{"username":"al","email":"alice@example.com","password":"123456"}`,
		"email sai":     `{"username":"alice","email":"alice","password":"123456"}`,
		"password ngắn": `{"username":"alice","email":"alice@example.com","password":"123"}`,
		"JSON hỏng":     `{{{`,
	} {
		resp, err := http.Post(srv.URL+"/api/register", "application/json", bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d", name, resp.StatusCode)
		}
	}

	resp, err := http.Get(srv.URL + "/api/register")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/register: expected 405, got %d", resp.StatusCode)
	}
}
