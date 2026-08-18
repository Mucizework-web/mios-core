package mqi

import "testing"

func TestCalculatePerfectMQI(t *testing.T) {
	score, err := Calculate(Input{
		ExecutionSuccess: true,
		Finalized:        true,
		Verified:         true,
		EvidenceLocked:   true,
		Settlement:       true,
		SecurityClean:    true,
		Auditable:        true,
		Reliable:         true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 7 dimensions are currently weighted equally.
	if score.Total != 100 {
		t.Fatalf("expected MQI 100, got %d", score.Total)
	}
}

func TestCalculatePartialMQI(t *testing.T) {
	score, err := Calculate(Input{
		ExecutionSuccess: true,
		Finalized:        true,
		Verified:         true,
		EvidenceLocked:   true,
		Settlement:       true,
		SecurityClean:    true,
		Auditable:        false,
		Reliable:         false,
	})
	if err != nil {
		t.Fatal(err)
	}

	if score.Total != 71 {
		t.Fatalf("expected MQI 71, got %d", score.Total)
	}
}

func TestMQIValidate(t *testing.T) {
	score := Score{Total: 101}
	if err := score.Validate(); err == nil {
		t.Fatal("expected invalid MQI to be rejected")
	}
}
