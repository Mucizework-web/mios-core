package wallet

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mios-platform/mios/internal/blockchain/solana"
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

func TestVerifyMainnetBlocked(t *testing.T) {
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "0")
	w := Wallet{Address: "0x123", Name: "test"}
	Verify(context.Background(), nil, &w, "ethereum", "mainnet")
	if w.Verified {
		t.Fatal("ethereum mainnet wallet must not be verified when MIOS_ALLOW_MAINNET=0")
	}
	if w.VerificationStatus != "MAINNET_BLOCKED" {
		t.Fatalf("expected MAINNET_BLOCKED, got %s", w.VerificationStatus)
	}
}

func TestVerifyUnverifiedWithoutRPC(t *testing.T) {
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "0")
	w := Wallet{Address: "EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu", Name: "devnet"}
	Verify(context.Background(), nil, &w, "solana", "solana-devnet")
	if w.Verified {
		t.Fatal("wallet must not be verified with nil gateway")
	}
	if !strings.Contains(w.VerificationStatus, "INSUFFICIENT_DATA") {
		t.Fatalf("expected INSUFFICIENT_DATA, got %s", w.VerificationStatus)
	}
}

func TestVerifyAccountNotFound(t *testing.T) {
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "0")
	// Gecersiz RPC uzerinde account sorgusu hata vermeli; wallet UNVERIFIED kalmali.
	gw := solana.New("http://localhost:0")
	w := Wallet{Address: "EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu", Name: "devnet"}
	Verify(context.Background(), gw, &w, "solana", "solana-devnet")
	if w.Verified {
		t.Fatal("wallet must not be verified with unreachable RPC")
	}
	if !strings.Contains(w.VerificationStatus, "RPC_ERROR") {
		t.Fatalf("expected RPC_ERROR, got %s", w.VerificationStatus)
	}
}
