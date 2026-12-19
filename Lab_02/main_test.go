package main

import "testing"

func TestChordLookupAndAddressUpdate(t *testing.T) {
	var nodes []*ChordNode
	for _, name := range []string{"Node-A", "Node-B", "Node-C", "Node-D"} {
		nd, err := NewChordNode(name)
		if err != nil {
			t.Fatal(err)
		}
		defer nd.Close()
		nodes = append(nodes, nd)
	}
	BuildRing(nodes)

	svc := "auth-service"
	RegisterService(nodes[0], svc, "192.168.1.10:8000")

	got, _, hops := LookupService(nodes[3], svc)
	if got != "192.168.1.10:8000" {
		t.Fatalf("expected 192.168.1.10:8000, got %s", got)
	}
	if len(hops) == 0 {
		t.Fatalf("expected routing hops")
	}

	// Cập nhật khi service đổi IP/Port mà không đổi tên định danh
	RegisterService(nodes[1], svc, "192.168.1.99:8081")
	got2, _, _ := LookupService(nodes[2], svc)
	if got2 != "192.168.1.99:8081" {
		t.Fatalf("expected updated endpoint, got %s", got2)
	}
}
