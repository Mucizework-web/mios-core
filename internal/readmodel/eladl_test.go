package readmodel

import "testing"

func TestELADLDecisionFromCanonical(t *testing.T) {
	c := Canonical{
		MQI:                  60,
		RiskScore:            50,
		ExecutionSuccessRate: 60,
		FinalizationRate:     60,
		VerificationRate:     60,
		EvidenceIntegrity:    60,
		SettlementSuccess:    60,
	}

	got := ELADLDecision(c)

	if got.Decision != "REVIEW" {
		t.Fatalf("expected REVIEW, got %s", got.Decision)
	}
}

func TestELADLDecisionBlocksCriticalCanonical(t *testing.T) {
	c := Canonical{
		MQI:                  10,
		RiskScore:            100,
		ExecutionSuccessRate: 0,
		FinalizationRate:     0,
		VerificationRate:     0,
		EvidenceIntegrity:    0,
		SettlementSuccess:    0,
	}

	got := ELADLDecision(c)

	if got.Decision != "BLOCK" {
		t.Fatalf("expected BLOCK, got %s", got.Decision)
	}
}

func TestELADLDecisionAllowsHealthyCanonical(t *testing.T) {
	c := Canonical{
		MQI:                  100,
		RiskScore:            0,
		ExecutionSuccessRate: 100,
		FinalizationRate:     100,
		VerificationRate:     100,
		EvidenceIntegrity:    100,
		SettlementSuccess:    100,
	}

	got := ELADLDecision(c)

	if got.Decision != "ALLOW" {
		t.Fatalf("expected ALLOW, got %s", got.Decision)
	}
}
