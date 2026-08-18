package eladl

func Calculate(in Inputs) ZulumScore {
	wash := clamp(100 - in.ExecutionSuccess)

	rugBase := average(
		100-in.SettlementSuccess,
		100-in.VerificationRate,
		100-in.EvidenceIntegrity,
	)

	manipulation := average(
		in.RiskScore,
		100-in.FinalizationRate,
		100-in.EvidenceIntegrity,
	)

	composite := average(wash, rugBase, manipulation)

	return ZulumScore{
		Wash:         wash,
		Rug:          rugBase,
		Manipulation: manipulation,
		Composite:    composite,
		Level:        level(composite),
	}
}

func Decide(in Inputs) Decision {
	score := Calculate(in)

	switch {
	case score.Composite >= 75:
		return Decision{
			Zulum:    score,
			Decision: "BLOCK",
			Reason:   "critical zulum risk",
		}
	case score.Composite >= 40:
		return Decision{
			Zulum:    score,
			Decision: "REVIEW",
			Reason:   "elevated zulum risk",
		}
	default:
		return Decision{
			Zulum:    score,
			Decision: "ALLOW",
			Reason:   "acceptable zulum risk",
		}
	}
}

func average(values ...uint64) uint64 {
	if len(values) == 0 {
		return 0
	}

	var total uint64
	for _, v := range values {
		total += clamp(v)
	}

	return total / uint64(len(values))
}

func clamp(v uint64) uint64 {
	if v > 100 {
		return 100
	}
	return v
}

func level(score uint64) string {
	switch {
	case score >= 75:
		return "HIGH"
	case score >= 40:
		return "MEDIUM"
	default:
		return "LOW"
	}
}
