package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

const orders = "/api/v1/orders"

func setup(t *testing.T) func(method, path, body string) (int, Order) {
	t.Helper()
	srv := httptest.NewServer(NewOrderService().Router())
	t.Cleanup(srv.Close)
	jwt := signJWT("test", time.Hour)
	return func(method, path, body string) (int, Order) {
		code, raw := request(srv.URL, method, path, jwt, body)
		var o Order
		_ = json.Unmarshal(raw, &o)
		return code, o
	}
}

func TestStatusCodes(t *testing.T) {
	do := setup(t)
	const good = `{"item":"x","amount":1}`
	for _, tc := range []struct {
		method, path, body string
		want               int
	}{
		{"GET", orders, "", 200},
		{"POST", orders, good, 201},
		{"POST", orders, `{"item":"  ","amount":1}`, 400},
		{"POST", orders, `{"item":"x","amount":0}`, 400},
		{"POST", orders, `not json`, 400},
		{"GET", orders + "/102", "", 200},
		{"GET", orders + "/abc", "", 400},
		{"GET", orders + "/999", "", 404},
		{"POST", orders + "/102/refund", "", 404},
		{"PATCH", orders + "/102", "", 405},
		{"PUT", orders + "/102", good, 200},
		{"POST", orders + "/102/pay", "", 200},
		{"POST", orders + "/102/pay", "", 409},
		{"PUT", orders + "/102", good, 409},
		{"DELETE", orders + "/102", "", 409},
		{"DELETE", orders + "/101", "", 200},
		{"DELETE", orders + "/101", "", 404},
	} {
		if got, _ := do(tc.method, tc.path, tc.body); got != tc.want {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, got, tc.want)
		}
	}
}

// Ở mọi trạng thái, một action chạy được khi và chỉ khi nó có trong _links
func TestLinksMatchBehaviour(t *testing.T) {
	setups := map[string][]string{"CREATED": nil, "PAID": {"pay"}, "SHIPPED": {"pay", "ship"}, "CANCELLED": {"cancel"}}
	actions := []struct{ name, method, suffix, body string }{
		{"pay", "POST", "/pay", ""}, {"cancel", "POST", "/cancel", ""}, {"ship", "POST", "/ship", ""},
		{"update", "PUT", "", `{"item":"x","amount":1}`}, {"delete", "DELETE", "", ""},
	}
	for status, steps := range setups {
		for _, a := range actions {
			do := setup(t)
			for _, s := range steps {
				do("POST", orders+"/101/"+s, "")
			}
			_, o := do("GET", orders+"/101", "")
			if o.Status != status {
				t.Fatalf("status = %s, want %s", o.Status, status)
			}
			_, linked := o.Links[a.name]
			if code, _ := do(a.method, orders+"/101"+a.suffix, a.body); (code == 200) != linked || (code != 200 && code != 409) {
				t.Errorf("%s/%s: linked=%v nhưng trả về %d", status, a.name, linked, code)
			}
		}
	}
}

func TestJWT(t *testing.T) {
	valid := signJWT("a", time.Hour)
	parts := strings.Split(valid, ".")
	forged := parts[0] + "." + base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"admin","exp":9999999999}`)) + "." + parts[2]
	for name, tc := range map[string]struct {
		header string
		ok     bool
	}{
		"hợp lệ":        {"Bearer " + valid, true},
		"thiếu":         {"", false},
		"sai scheme":    {"Basic " + valid, false},
		"sửa payload":   {"Bearer " + forged, false},
		"hết hạn":       {"Bearer " + signJWT("a", -time.Second), false},
		"không đủ phần": {"Bearer abc", false},
	} {
		if _, err := verifyJWT(tc.header); (err == nil) != tc.ok {
			t.Errorf("%s: err=%v", name, err)
		}
	}
}

// Hợp đồng OpenAPI và router phải có đúng cùng một tập (method, path)
func TestOpenAPIMatchesRouter(t *testing.T) {
	var spec struct {
		OpenAPI string                    `yaml:"openapi"`
		Paths   map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(openAPISpec, &spec); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(spec.OpenAPI, "3.0") {
		t.Fatalf("openapi = %s", spec.OpenAPI)
	}
	documented := map[string]bool{}
	for path, item := range spec.Paths {
		for method := range item {
			if method != "parameters" {
				documented[strings.ToUpper(method)+" "+path] = true
			}
		}
	}
	param := regexp.MustCompile(`:(\w+)`)
	for _, r := range NewOrderService().Router().Routes() {
		key := r.Method + " " + param.ReplaceAllString(r.Path, "{$1}")
		if !documented[key] {
			t.Errorf("thiếu trong openapi.yaml: %s", key)
		}
		delete(documented, key)
	}
	for key := range documented {
		t.Errorf("có trong openapi.yaml nhưng router không phục vụ: %s", key)
	}
}
