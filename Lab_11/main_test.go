package main

import (
	"strings"
	"testing"
)

func TestRESTfulOrderServiceHATEOASAndJWT(t *testing.T) {
	unauth, created, getOK, paid, conflict := runRESTDemo()
	if unauth != 401 {
		t.Fatalf("expected 401 without JWT, got %d", unauth)
	}
	if created != 201 {
		t.Fatalf("expected 201 Created, got %d", created)
	}
	if getOK != 200 || paid != 200 {
		t.Fatalf("expected 200 on GET/PAY, got %d / %d", getOK, paid)
	}
	if conflict != 409 {
		t.Fatalf("expected 409 Conflict deleting PAID order, got %d", conflict)
	}
	if !strings.Contains(string(openAPISpec), "openapi: 3.0") {
		t.Fatalf("expected valid OpenAPI 3.0 YAML specification")
	}
}
