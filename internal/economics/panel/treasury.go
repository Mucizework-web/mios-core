package panel

import (
	"fmt"

	"github.com/mios-platform/mios/internal/treasury"
)

const TreasuryBankRole = "TREASURY_BANK"

type TreasuryInfo struct {
	ID      string
	Name    string
	Network string
	Address string
	Balance float64
}

func ResolveTreasury(path, network string) (TreasuryInfo, error) {
	if path == "" {
		return TreasuryInfo{}, fmt.Errorf("treasury registry path is required")
	}
	if network == "" {
		return TreasuryInfo{}, fmt.Errorf("network is required")
	}

	registry, err := treasury.Load(path)
	if err != nil {
		return TreasuryInfo{}, fmt.Errorf("load treasury registry: %w", err)
	}

	wallet, err := registry.FindWallet(network, TreasuryBankRole)
	if err != nil {
		return TreasuryInfo{}, fmt.Errorf("resolve treasury bank: %w", err)
	}

	return TreasuryInfo{
		ID:      wallet.ID,
		Name:    wallet.Name,
		Network: network,
		Address: wallet.Address,
		Balance: wallet.BalanceTRY,
	}, nil
}
