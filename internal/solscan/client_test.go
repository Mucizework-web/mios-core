package solscan

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestSolscanMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(crossCheckResponse{Success: true, Data: []Transfer{{TransID: "other"}}})
	}))
	defer server.Close()
	os.Setenv("SOLSCAN_API_URL", server.URL)
	c := NewClient()
	status, err := c.CrossCheck("sig", "from", "to", "1")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if status != "FAIL" {
		t.Fatalf("expected FAIL, got %s", status)
	}
}

func TestSolscanPass(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(crossCheckResponse{Success: true, Data: []Transfer{{TransID: "sig", From: "from", To: "to", Amount: "1"}}})
	}))
	defer server.Close()
	os.Setenv("SOLSCAN_API_URL", server.URL)
	c := NewClient()
	status, err := c.CrossCheck("sig", "from", "to", "1")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if status != "PASS" {
		t.Fatalf("expected PASS, got %s", status)
	}
}

func TestSolscanUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	os.Setenv("SOLSCAN_API_URL", server.URL)
	c := NewClient()
	status, err := c.CrossCheck("sig", "from", "to", "1")
	if err == nil {
		t.Fatalf("expected error")
	}
	if status != "UNAVAILABLE" {
		t.Fatalf("expected UNAVAILABLE, got %s", status)
	}
}

func TestSolscan429(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		json.NewEncoder(w).Encode(crossCheckResponse{Success: true, Data: []Transfer{{TransID: "sig", From: "from", To: "to", Amount: "1"}}})
	}))
	defer server.Close()
	os.Setenv("SOLSCAN_API_URL", server.URL)
	c := NewClient()
	status, err := c.CrossCheck("sig", "from", "to", "1")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if status != "PASS" {
		t.Fatalf("expected PASS after retry, got %s", status)
	}
	if calls != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
}

func TestSolscanRealUnavailable(t *testing.T) {
	os.Setenv("SOLSCAN_API_URL", fmt.Sprintf("%s/invalid", "http://localhost:1"))
	c := NewClient()
	status, err := c.CrossCheck("sig", "from", "to", "1")
	if err == nil {
		t.Fatalf("expected error")
	}
	if status != "UNAVAILABLE" {
		t.Fatalf("expected UNAVAILABLE, got %s", status)
	}
}
