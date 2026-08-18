package governance

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	solanarpc "github.com/mios-platform/mios/internal/blockchain/solana"
)

func mockSquadsProgram() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintln(w, `{"jsonrpc":"2.0","result":{"context":{"apiVersion":"2.0.10","slot":123},"value":{"data":["","base64"],"executable":true,"lamports":83637,"owner":"BPFLoaderUpgradeab1e11111111111111111111111"}},"id":1}`)
	}))
}

func TestVerifyProgram(t *testing.T) {
	server := mockSquadsProgram()
	defer server.Close()

	gateway := solanarpc.New(server.URL)
	pv, err := VerifyProgram(context.Background(), gateway)
	if err != nil {
		t.Fatalf("verify program: %v", err)
	}
	if !pv.Exists {
		t.Fatal("expected program to exist")
	}
	if !pv.Executable {
		t.Fatal("expected program to be executable")
	}
	if pv.Owner == "" {
		t.Fatal("expected owner")
	}
}
