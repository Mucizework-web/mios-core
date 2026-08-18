package eladl

import "testing"

func TestDecisionBoundaries(t *testing.T) {
	tests := []struct {
		name       string
		score      uint64
		wantLevel  string
		wantAction string
	}{
		{"allow-0", 0, "LOW", "ALLOW"},
		{"allow-39", 39, "LOW", "ALLOW"},
		{"review-40", 40, "MEDIUM", "REVIEW"},
		{"review-74", 74, "MEDIUM", "REVIEW"},
		{"block-75", 75, "HIGH", "BLOCK"},
		{"block-100", 100, "HIGH", "BLOCK"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Decide(Inputs{
				ExecutionSuccess:  100 - tt.score,
				FinalizationRate:  100 - tt.score,
				VerificationRate:  100 - tt.score,
				EvidenceIntegrity: 100 - tt.score,
				SettlementSuccess: 100 - tt.score,
				RiskScore:         tt.score,
			})

			if got.Zulum.Level != tt.wantLevel {
				t.Fatalf("level: got %s want %s", got.Zulum.Level, tt.wantLevel)
			}

			if got.Decision != tt.wantAction {
				t.Fatalf("decision: got %s want %s", got.Decision, tt.wantAction)
			}
		})
	}
}

func TestClamp(t *testing.T) {
	if got := clamp(101); got != 100 {
		t.Fatalf("clamp(101): got %d want 100", got)
	}

	if got := clamp(100); got != 100 {
		t.Fatalf("clamp(100): got %d want 100", got)
	}
}
