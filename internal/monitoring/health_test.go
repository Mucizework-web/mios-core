package monitoring

import (
	"context"
	"os"
	"testing"
)

func TestHealthDefaultBlocked(t *testing.T) {
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "0")
	_ = os.Unsetenv("SOLANA_RPC_URL")
	_ = os.Unsetenv("SOLANA_PRIVATE_RPC_URL")

	snap := Collect(context.Background())
	if snap.Overall != "DEGRADED" {
		t.Fatalf("expected overall DEGRADED, got %s", snap.Overall)
	}
	if len(snap.Components) == 0 {
		t.Fatal("expected components")
	}
	for _, c := range snap.Components {
		if c.Name == "E34" && c.Status != "BLOCKED" {
			t.Fatalf("expected E34 BLOCKED, got %s", c.Status)
		}
		if c.Name == "RPC" && c.Status != "INSUFFICIENT_DATA" {
			t.Fatalf("expected RPC INSUFFICIENT_DATA, got %s", c.Status)
		}
	}
}
