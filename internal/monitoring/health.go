package monitoring

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mios-platform/mios/internal/blockchain/solana"
	"github.com/mios-platform/mios/internal/e34"
	"github.com/mios-platform/mios/internal/rpc"
	"github.com/mios-platform/mios/internal/wallet"
)

// ComponentHealth, tek bir production bileseninin saglik durumunu temsil eder.
type ComponentHealth struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Details   string `json:"details"`
	CheckedAt string `json:"checked_at"`
}

// Snapshot, MIOS production ortaminin saglik ozetidir.
type Snapshot struct {
	Timestamp  time.Time         `json:"timestamp"`
	Overall    string            `json:"overall"`
	Components []ComponentHealth `json:"components"`
}

// Collect, mevcut konfigurasyon ve erisilebilirlik uzerinden minimum saglik snapshot'u olusturur.
// Gercek production kanitlari yoksa bilesen UNHEALTHY/INSUFFICIENT_DATA olarak isaretlenir.
func Collect(ctx context.Context) Snapshot {
	now := time.Now().UTC().Format(time.RFC3339)
	var components []ComponentHealth

	// RPC health
	rpcProvider := rpc.Load("solana")
	rpcStatus := "INSUFFICIENT_DATA"
	rpcDetails := "no RPC configured"
	if rpcProvider.Label() != "NOT_CONFIGURED" {
		rpcDetails = fmt.Sprintf("url=%s label=%s", rpcProvider.URL(), rpcProvider.Label())
		if err := rpcProvider.Health(ctx); err != nil {
			rpcStatus = "UNHEALTHY"
			rpcDetails += "; health failed: " + err.Error()
		} else {
			rpcStatus = "REACHABLE"
		}
	}
	components = append(components, ComponentHealth{Name: "RPC", Status: rpcStatus, Details: rpcDetails, CheckedAt: now})

	// Runtime health (env readiness)
	runtimeStatus := "INSUFFICIENT_DATA"
	runtimeDetails := "MIOS_ALLOW_MAINNET=0"
	if os.Getenv("MIOS_ALLOW_MAINNET") == "1" {
		runtimeStatus = "UNLOCKED"
		runtimeDetails = "MIOS_ALLOW_MAINNET=1"
	}
	components = append(components, ComponentHealth{Name: "Runtime", Status: runtimeStatus, Details: runtimeDetails, CheckedAt: now})

	// E-34 readiness
	e34Status := "INSUFFICIENT_DATA"
	if e34.Status() == e34.Pass {
		e34Status = "READY"
	} else {
		e34Status = "BLOCKED"
	}
	components = append(components, ComponentHealth{Name: "E34", Status: e34Status, Details: "see internal/e34/gates.go", CheckedAt: now})

	// Wallet verification (placeholder; gercek VerifyAll cagrilmaz cunku production RPC yok)
	walletStatus := "INSUFFICIENT_DATA"
	walletDetails := "wallet verification requires explicit RPC"
	if _, err := wallet.LoadAll(); err == nil {
		walletStatus = "LOADED"
		walletDetails = "internal ledger loaded; on-chain verification pending"
	}
	components = append(components, ComponentHealth{Name: "Wallet", Status: walletStatus, Details: walletDetails, CheckedAt: now})

	// Solana gateway reachability (only if RPC configured)
	gwStatus := "INSUFFICIENT_DATA"
	gwDetails := "no gateway configured"
	if rpcProvider.Label() != "NOT_CONFIGURED" {
		gw := solana.New(rpcProvider.URL())
		slot, err := gw.Slot(ctx)
		if err != nil {
			gwStatus = "UNHEALTHY"
			gwDetails = "slot query failed: " + err.Error()
		} else {
			gwStatus = "SYNCED"
			gwDetails = fmt.Sprintf("finalized slot=%d", slot)
		}
	}
	components = append(components, ComponentHealth{Name: "Gateway", Status: gwStatus, Details: gwDetails, CheckedAt: now})

	// Settlement (production feed yok; internal ledger/token listesi yukleniyorsa LOADED)
	settlementStatus := "INSUFFICIENT_DATA"
	settlementDetails := "real-time settlement feed not connected"
	components = append(components, ComponentHealth{Name: "Settlement", Status: settlementStatus, Details: settlementDetails, CheckedAt: now})

	// Verification (production feed yok; evidence retention mevcutsa LOADED)
	verificationStatus := "INSUFFICIENT_DATA"
	verificationDetails := "real-time verification feed not connected"
	components = append(components, ComponentHealth{Name: "Verification", Status: verificationStatus, Details: verificationDetails, CheckedAt: now})

	// CFEL evidence retention
	cfelStatus := "INSUFFICIENT_DATA"
	cfelDetails := "no CFEL evidence on disk"
	root := os.Getenv("MIOS_ROOT")
	if root == "" {
		wd, _ := os.Getwd()
		root = wd
	}
	if _, err := os.Stat(filepath.Join(root, "evidence", "p2-cfel.json")); err == nil {
		cfelStatus = "LOADED"
		cfelDetails = "evidence/p2-cfel.json present; realtime CFEL feed not connected"
	}
	components = append(components, ComponentHealth{Name: "CFEL", Status: cfelStatus, Details: cfelDetails, CheckedAt: now})

	overall := "UNHEALTHY"
	if e34Status == "READY" {
		overall = "HEALTHY"
	} else if e34Status == "BLOCKED" {
		overall = "DEGRADED"
	}

	return Snapshot{
		Timestamp:  time.Now().UTC(),
		Overall:    overall,
		Components: components,
	}
}
