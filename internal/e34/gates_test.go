package e34

import (
	"os"
	"testing"
)

func TestStatusBlockedByDefault(t *testing.T) {
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "0")
	_ = os.Unsetenv("MIOS_SOLANA_RPC")
	_ = os.Unsetenv("SOLANA_RPC_URL")
	_ = os.Unsetenv("SOLANA_PRIVATE_RPC_URL")
	_ = os.Unsetenv("SOLANA_KEYPAIR_PATH")
	_ = os.Unsetenv("MIOS_PRODUCTION_SIGNER")

	if Status() != Blocked {
		t.Fatalf("E-34 default should be BLOCKED, got %s", Status())
	}

	summary := Summary()
	if summary[Pass] < 1 {
		t.Fatal("Evidence retention should be PASS")
	}
	if summary[Blocked] == 0 && summary[NotConfigured] == 0 {
		t.Fatal("Expected some BLOCKED or NOT_CONFIGURED gates")
	}
}

func TestMainnetRPCGateNotPassWithEnvOnly(t *testing.T) {
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "0")
	_ = os.Setenv("SOLANA_RPC_URL", "https://api.mainnet-beta.solana.com")
	_ = os.Setenv("SOLANA_PRIVATE_RPC_URL", "https://private-rpc.example.com")

	reg := Registry()
	foundMainnet := false
	for _, g := range reg {
		if g.Name == "MAINNET_RPC" {
			if g.Status == Pass {
				t.Fatalf("MAINNET_RPC gate should NOT PASS with env-only config, got %s", g.Status)
			}
			foundMainnet = true
		}
	}
	if !foundMainnet {
		t.Fatal("MAINNET_RPC gate not found")
	}

	_ = os.Unsetenv("SOLANA_RPC_URL")
	_ = os.Unsetenv("SOLANA_PRIVATE_RPC_URL")
}

func TestProductionKeyGateNotPassWithEnvOnly(t *testing.T) {
	_ = os.Setenv("SOLANA_KEYPAIR_PATH", "/path/to/keypair.json")

	reg := Registry()
	for _, g := range reg {
		if g.Name == "PRODUCTION_KEY_MANAGEMENT" {
			if g.Status == Pass {
				t.Fatalf("PRODUCTION_KEY_MANAGEMENT should NOT PASS with env-only key path, got %s", g.Status)
			}
			return
		}
	}
	t.Fatal("PRODUCTION_KEY_MANAGEMENT gate not found")
}
