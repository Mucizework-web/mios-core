package readmodel

import (
	"context"
	"fmt"
	"os"

	"github.com/mios-platform/mios/internal/blockchain/solana"
	"github.com/mios-platform/mios/internal/economics"
	"github.com/mios-platform/mios/internal/governance"
)

// Build, verifikasyon ve ekonomics katmanlarını tek canonical
// readmodel'de birleştirir. Bu fonksiyon tüm panellerin ortak
// veri kaynağıdır.
func Build(
	ctx context.Context,
	rpc string,
	signature string,
	treasuryAddress string,
) (Canonical, error) {
	if signature == "" {
		return Canonical{}, fmt.Errorf("signature is required")
	}

	if rpc == "" {
		return Canonical{}, fmt.Errorf("rpc is required")
	}

	// Network isolation: devnet seçiliyken mainnet verisi gelmemeli.
	if os.Getenv("MIOS_NETWORK") != "" && os.Getenv("MIOS_NETWORK") != "solana-devnet" {
		if rpc != "https://api.devnet.solana.com" && !isDevnet(rpc) {
			return Canonical{}, fmt.Errorf("network isolation: expected devnet, got %s", rpc)
		}
	}

	gateway := solana.New(rpc)

	obs, snapshot, score, err := economics.ObserveTransaction(ctx, gateway, signature, treasuryAddress)
	if err != nil {
		return Canonical{}, fmt.Errorf("economic observation: %w", err)
	}

	// E-33 durumu
	e33 := governance.CheckSquadsV4Readiness()
	e33Status := "NOT_READY"
	if e33.Ready {
		e33Status = "READY"
	}

	// E-34 durumu
	e34Status := "BLOCKED"
	if os.Getenv("MIOS_ALLOW_MAINNET") == "1" {
		e34Status = "UNLOCKED"
	}

	return FromObservation(rpc, obs, snapshot, score, e33Status, e34Status), nil
}

func isDevnet(url string) bool {
	return url == "https://api.devnet.solana.com" ||
		url == "http://api.devnet.solana.com" ||
		url == "https://devnet.solana.com" ||
		url == "devnet"
}
