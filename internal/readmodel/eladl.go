package readmodel

import "github.com/mios-platform/mios/internal/eladl"

// ELADLDecision, canonical readmodel metriklerini EL-ADL karar motoruna bağlar.
func ELADLDecision(c Canonical) eladl.Decision {
	return eladl.Decide(eladl.Inputs{
		MQI:               c.MQI,
		RiskScore:         c.RiskScore,
		ExecutionSuccess:  c.ExecutionSuccessRate,
		FinalizationRate:  c.FinalizationRate,
		VerificationRate:  c.VerificationRate,
		EvidenceIntegrity: c.EvidenceIntegrity,
		SettlementSuccess: c.SettlementSuccess,
	})
}
