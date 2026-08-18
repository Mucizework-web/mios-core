package execution

import (
	"testing"

	"github.com/mios-platform/mios/internal/treasury"
)

func TestBuildPaymentPlanFromTreasury(t *testing.T) {
	registry := treasury.Registry{
		Version: "1.0.0",
		Chain:   "ethereum",
		Network: "mainnet",
		Wallets: []treasury.Wallet{
			{
				ID:      "13_HAZINE_MERKEZ_BANKASI",
				Name:    "13_HAZINE_MERKEZ_BANKASI",
				Address: "0x2f3560df5eb99e4a89a0cd0e4576d061f4a2cbc2",
				Role:    "TREASURY_BANK",
				Status:  "ENABLED",
			},
		},
	}

	plan, err := BuildPaymentPlanFromTreasury(
		registry,
		"mainnet",
		"ETH",
		"source",
		"destination",
		1000000,
		25,
	)
	if err != nil {
		t.Fatal(err)
	}

	if plan.FeeAmount != 2500 {
		t.Fatalf("expected fee 2500, got %d", plan.FeeAmount)
	}

	if plan.NetAmount != 997500 {
		t.Fatalf("expected net 997500, got %d", plan.NetAmount)
	}

	if plan.FeeRecipient != "0x2f3560df5eb99e4a89a0cd0e4576d061f4a2cbc2" {
		t.Fatalf("unexpected fee recipient: %s", plan.FeeRecipient)
	}
}
