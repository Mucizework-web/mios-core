package execution

import (
	"fmt"

	"github.com/mios-platform/mios/internal/treasury"
)

const TreasuryFeeRole = "TREASURY_BANK"

// BuildPaymentPlanFromTreasury resolves the chain/network treasury wallet
// and injects its address as the MIOS fee recipient.
func BuildPaymentPlanFromTreasury(
	registry treasury.Registry,
	network string,
	asset string,
	source string,
	destination string,
	amount uint64,
	basisPoints uint64,
) (PaymentPlan, error) {
	if network == "" {
		return PaymentPlan{}, fmt.Errorf("network is required")
	}

	wallet, err := registry.FindWallet(network, TreasuryFeeRole)
	if err != nil {
		return PaymentPlan{}, fmt.Errorf("resolve MIOS fee recipient: %w", err)
	}

	if wallet.Address == "" {
		return PaymentPlan{}, fmt.Errorf("resolved treasury wallet has empty address")
	}

	return BuildPaymentPlan(
		network,
		asset,
		source,
		destination,
		amount,
		basisPoints,
		wallet.Address,
	)
}
