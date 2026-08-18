package governance

import "fmt"

// RiskInput, risk skoru hesaplaması için kullanılan faktörlerdir.
type RiskInput struct {
	InvalidDestination  bool
	UnauthorizedSigner  bool
	MissingFeePayer     bool
	SimulationFailure   bool
	InvalidEvidence     bool
	RPCVerificationFail bool
	InvalidMessage      bool
	GovernanceThreshold bool
	WrongNetwork        bool
	WrongTreasury       bool
	InsufficientBalance bool
}

// Score, RiskInput'teki her pozitif faktör için 1 puan toplar.
// Toplam 0-11 arasındadır.
func (in RiskInput) Score() uint64 {
	var s uint64
	if in.InvalidDestination {
		s++
	}
	if in.UnauthorizedSigner {
		s++
	}
	if in.MissingFeePayer {
		s++
	}
	if in.SimulationFailure {
		s++
	}
	if in.InvalidEvidence {
		s++
	}
	if in.RPCVerificationFail {
		s++
	}
	if in.InvalidMessage {
		s++
	}
	if in.GovernanceThreshold {
		s++
	}
	if in.WrongNetwork {
		s++
	}
	if in.WrongTreasury {
		s++
	}
	if in.InsufficientBalance {
		s++
	}
	return s
}

// Classify, risk skorunu seviyelere ayırır:
// <7 STANDARD, >=7 CRITICAL, >=9 EMERGENCY FREEZE.
func Classify(score uint64) (level string, freeze bool, err error) {
	switch {
	case score >= 9:
		return "EMERGENCY_FREEZE", true, fmt.Errorf("emergency freeze: risk score %d", score)
	case score >= 7:
		return "CRITICAL", false, nil
	case score < 7:
		return "STANDARD", false, nil
	default:
		return "STANDARD", false, nil
	}
}
