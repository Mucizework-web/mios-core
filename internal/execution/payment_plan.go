package execution

import (
	"fmt"

	"github.com/mios-platform/mios/internal/economics"
)

type PaymentPlan struct {
	Network      string
	Asset        string
	Source       string
	Destination  string
	GrossAmount  uint64
	FeeAmount    uint64
	NetAmount    uint64
	FeeRecipient string
}

func BuildPaymentPlan(
	network string,
	asset string,
	source string,
	destination string,
	amount uint64,
	basisPoints uint64,
	feeRecipient string,
) (PaymentPlan, error) {
	if network == "" {
		return PaymentPlan{}, fmt.Errorf("network is required")
	}
	if asset == "" {
		return PaymentPlan{}, fmt.Errorf("asset is required")
	}
	if source == "" {
		return PaymentPlan{}, fmt.Errorf("source is required")
	}
	if destination == "" {
		return PaymentPlan{}, fmt.Errorf("destination is required")
	}
	if feeRecipient == "" {
		return PaymentPlan{}, fmt.Errorf("fee recipient is required")
	}

	quote, err := economics.CalculateFee(amount, basisPoints)
	if err != nil {
		return PaymentPlan{}, err
	}

	quote.Asset = asset
	quote.Network = network

	return PaymentPlan{
		Network:      network,
		Asset:        asset,
		Source:       source,
		Destination:  destination,
		GrossAmount:  quote.GrossAmount,
		FeeAmount:    quote.FeeAmount,
		NetAmount:    quote.NetAmount,
		FeeRecipient: feeRecipient,
	}, nil
}
