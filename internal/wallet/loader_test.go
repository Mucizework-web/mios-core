package wallet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadAllSourceSeparation(t *testing.T) {
	if err := os.Setenv("MIOS_ROOT", filepath.Join("..", "..")); err != nil {
		t.Fatalf("env set: %v", err)
	}
	// Mainnet varsayılan kapalı olsun.
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "0")
	regs, err := LoadAll()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(regs) == 0 {
		t.Fatal("registries empty")
	}

	for key, reg := range regs {
		if len(reg.Wallets) == 0 {
			t.Fatalf("%s: wallets empty", key)
		}
		for _, w := range reg.Wallets {
			if w.Address == "" {
				t.Fatalf("%s: wallet address missing", key)
			}
			if w.Role == "" {
				t.Fatalf("%s: wallet role missing", key)
			}
			if w.Source != "INTERNAL_LEDGER" {
				t.Fatalf("%s: wallet %s source is %s, expected INTERNAL_LEDGER", key, w.Name, w.Source)
			}
			if w.VerificationStatus == "" || strings.Contains(w.VerificationStatus, "CANONICAL") {
				t.Fatalf("%s: wallet %s has invalid verification_status %s", key, w.Name, w.VerificationStatus)
			}
			if reg.Chain == "ethereum" && reg.Network == "mainnet" && w.VerificationStatus != "MAINNET_BLOCKED" {
				t.Fatalf("%s: mainnet wallet %s should be MAINNET_BLOCKED, got %s", key, w.Name, w.VerificationStatus)
			}
			if reg.Chain == "ethereum" && reg.Network == "mainnet" && w.Verified {
				t.Fatalf("%s: mainnet wallet %s must not be verified", key, w.Name)
			}
		}
	}
}
