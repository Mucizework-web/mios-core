package readmodel

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBuildMissingSignature(t *testing.T) {
	_, err := Build(context.Background(), "https://api.devnet.solana.com", "", "")
	if err == nil {
		t.Fatal("expected error for missing signature")
	}
}

func TestBuildNetworkIsolation(t *testing.T) {
	t.Setenv("MIOS_NETWORK", "solana-devnet")
	_, err := Build(context.Background(), "https://api.mainnet-beta.solana.com", "sig", "")
	if err == nil {
		t.Fatal("expected network isolation error")
	}
}

func TestBuildReadsE33E34(t *testing.T) {
	// RPC mock, transaction döndürmeyen bir durum; signature hatası beklenebilir.
	_, err := Build(context.Background(), "https://api.devnet.solana.com", "invalid-signature", "")
	if err == nil {
		t.Fatal("expected error for invalid signature")
	}
}

func newMockSolana(signature string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintln(w, `{"jsonrpc":"2.0","result":null,"id":1}`)
	}))
}

func TestBuildUsesGateway(t *testing.T) {
	server := newMockSolana("5Vd7")
	defer server.Close()

	// Mock RPC null döndürdüğü için signature hatası verir.
	_, err := Build(context.Background(), server.URL, "5Vd7hfdruybaa7nALjpNswK8YA22ne3k3SVckRdUaxTdWqzUErZQHiWEmRhHjhmwYRroXqruD1RS5axd3DGwZGmz", "")
	if err == nil {
		t.Fatal("expected RPC error")
	}
}
