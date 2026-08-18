package governance

import (
	"strings"
	"testing"
)

func TestRiskScoreStandard(t *testing.T) {
	in := RiskInput{}
	score := in.Score()
	if score != 0 {
		t.Fatalf("expected 0, got %d", score)
	}
	level, freeze, err := Classify(score)
	if level != "STANDARD" || freeze || err != nil {
		t.Fatalf("unexpected: %s %v %v", level, freeze, err)
	}
}

func TestRiskScoreCritical(t *testing.T) {
	in := RiskInput{InvalidDestination: true, UnauthorizedSigner: true, WrongNetwork: true, WrongTreasury: true, MissingFeePayer: true, SimulationFailure: true, InvalidEvidence: true}
	score := in.Score()
	if score != 7 {
		t.Fatalf("expected 7, got %d", score)
	}
	level, freeze, err := Classify(score)
	if level != "CRITICAL" || freeze || err != nil {
		t.Fatalf("unexpected: %s %v %v", level, freeze, err)
	}
}

func TestRiskScoreEmergencyFreeze(t *testing.T) {
	in := RiskInput{InvalidDestination: true, UnauthorizedSigner: true, WrongNetwork: true, WrongTreasury: true, MissingFeePayer: true, SimulationFailure: true, InvalidEvidence: true, RPCVerificationFail: true, InvalidMessage: true}
	score := in.Score()
	if score != 9 {
		t.Fatalf("expected 9, got %d", score)
	}
	level, freeze, err := Classify(score)
	if !freeze || !strings.Contains(level, "EMERGENCY") {
		t.Fatalf("expected emergency freeze, got %s %v %v", level, freeze, err)
	}
}
