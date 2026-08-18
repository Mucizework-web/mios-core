package eladl

import "testing"

func TestCalculateLowRisk(t *testing.T) {
	got := Calculate(Inputs{
		MQI:               90,
		RiskScore:         10,
		ExecutionSuccess:  100,
		FinalizationRate:  100,
		VerificationRate:  100,
		EvidenceIntegrity: 100,
		SettlementSuccess: 100,
	})

	if got.Composite >= 40 {
		t.Fatalf("expected low composite risk, got %d", got.Composite)
	}

	if got.Level != "LOW" {
		t.Fatalf("expected LOW, got %s", got.Level)
	}
}

func TestDecideHighRisk(t *testing.T) {
	got := Decide(Inputs{
		MQI:               10,
		RiskScore:         100,
		ExecutionSuccess:  0,
		FinalizationRate:  0,
		VerificationRate:  0,
		EvidenceIntegrity: 0,
		SettlementSuccess: 0,
	})

	if got.Decision != "BLOCK" {
		t.Fatalf("expected BLOCK, got %s", got.Decision)
	}
}

func TestDecideReview(t *testing.T) {
	got := Decide(Inputs{
		MQI:               60,
		RiskScore:         50,
		ExecutionSuccess:  60,
		FinalizationRate:  60,
		VerificationRate:  60,
		EvidenceIntegrity: 60,
		SettlementSuccess: 60,
	})

	if got.Decision != "REVIEW" {
		t.Fatalf("expected REVIEW, got %s", got.Decision)
	}
}
