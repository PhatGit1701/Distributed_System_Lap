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
