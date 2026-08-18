package panel

import (
	"testing"
)

func TestBuildEconomicPanel(t *testing.T) {
	summary := Summary{
		SettlementCount: 10,
		SuccessfulCount: 9,
		FinalizedCount:  8,
		VerifiedCount:   7,
		CFELLockedCount: 7,
		GrossVolume:     1000000,
		FeeRevenue:      25000,
		NetworkCost:     500,
		NetRevenue:      24500,
	}

	snapshot, err := Build(Inputs{
		MQI:             87,
		RiskScore:       12,
		TreasuryBalance: 500000,
		Summary:         summary,
	})
	if err != nil {
		t.Fatal(err)
	}

	if snapshot.MQI != 87 {
		t.Fatalf("unexpected MQI: %d", snapshot.MQI)
	}

	if snapshot.ExecutionSuccess != 90 {
		t.Fatalf("expected execution success 90, got %d", snapshot.ExecutionSuccess)
	}

	if snapshot.FinalizationRate != 80 {
		t.Fatalf("expected finalization 80, got %d", snapshot.FinalizationRate)
	}

	if snapshot.VerificationRate != 70 {
		t.Fatalf("expected verification 70, got %d", snapshot.VerificationRate)
	}

	if snapshot.EvidenceIntegrity != 70 {
		t.Fatalf("expected evidence integrity 70, got %d", snapshot.EvidenceIntegrity)
	}

	if snapshot.FeeRevenue != 25000 {
		t.Fatalf("unexpected fee revenue: %d", snapshot.FeeRevenue)
	}

	if snapshot.NetworkCost != 500 {
		t.Fatalf("unexpected network cost: %d", snapshot.NetworkCost)
	}

	if snapshot.NetRevenue != 24500 {
		t.Fatalf("unexpected net revenue: %d", snapshot.NetRevenue)
	}
}

func TestBuildRejectsInvalidMQI(t *testing.T) {
	_, err := Build(Inputs{
		MQI: 101,
	})

	if err == nil {
		t.Fatal("expected invalid MQI to be rejected")
	}
}

func TestBuildRejectsInvalidRisk(t *testing.T) {
	_, err := Build(Inputs{
		RiskScore: 101,
	})

	if err == nil {
		t.Fatal("expected invalid risk score to be rejected")
	}
}
