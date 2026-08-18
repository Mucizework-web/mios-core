package execution

import "testing"

func TestBuildPaymentPlan(t *testing.T) {
	plan, err := BuildPaymentPlan(
		"solana-devnet",
		"SOL",
		"source",
		"destination",
		1000000,
		25,
		"mios-treasury",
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
}
