package mqi

import "fmt"

type Input struct {
	ExecutionSuccess bool
	Finalized        bool
	Verified         bool
	EvidenceLocked   bool
	Settlement       bool
	SecurityClean    bool
	Auditable        bool
	Reliable         bool
}

type Score struct {
	ExecutionIntegrity    uint64 `json:"execution_integrity"`
	VerificationIntegrity uint64 `json:"verification_integrity"`
	EvidenceIntegrity     uint64 `json:"evidence_integrity"`
	SettlementIntegrity   uint64 `json:"settlement_integrity"`
	Security              uint64 `json:"security"`
	Auditability          uint64 `json:"auditability"`
	Reliability           uint64 `json:"reliability"`
	Total                 uint64 `json:"total"`
}

func Calculate(in Input) (Score, error) {
	score := Score{
		ExecutionIntegrity:    boolScore(in.ExecutionSuccess),
		VerificationIntegrity: boolScore(in.Finalized && in.Verified),
		EvidenceIntegrity:     boolScore(in.EvidenceLocked),
		SettlementIntegrity:   boolScore(in.Settlement && in.Verified),
		Security:              boolScore(in.SecurityClean),
		Auditability:          boolScore(in.Auditable),
		Reliability:           boolScore(in.Reliable),
	}

	score.Total =
		score.ExecutionIntegrity +
			score.VerificationIntegrity +
			score.EvidenceIntegrity +
			score.SettlementIntegrity +
			score.Security +
			score.Auditability +
			score.Reliability

	// Seven dimensions × 100, normalized to 100.
	score.Total = score.Total * 100 / 700

	return score, nil
}

func boolScore(v bool) uint64 {
	if v {
		return 100
	}
	return 0
}

func (s Score) Validate() error {
	if s.Total > 100 {
		return fmt.Errorf("MQI total out of range: %d", s.Total)
	}
	return nil
}
