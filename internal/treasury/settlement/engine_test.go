package settlement

import "testing"

func TestSettlementLifecycle(t *testing.T) {
	s, err := New(
		"SET-001",
		"solana-devnet",
		"SOL",
		"source",
		"destination",
		"fee-wallet",
		1000000,
		2500,
	)
	if err != nil {
		t.Fatal(err)
	}

	if s.NetAmount != 997500 {
		t.Fatalf("expected net 997500, got %d", s.NetAmount)
	}

	if s.Status != StatusPlanned {
		t.Fatalf("expected PLANNED, got %s", s.Status)
	}

	if err := s.MarkSubmitted("test-signature"); err != nil {
		t.Fatal(err)
	}

	if err := s.MarkFinalized(12345); err != nil {
		t.Fatal(err)
	}

	if err := s.MarkVerified("SOL-12345"); err != nil {
		t.Fatal(err)
	}

	if s.Status != StatusVerified {
		t.Fatalf("expected VERIFIED, got %s", s.Status)
	}

	if !s.Verified {
		t.Fatal("expected verified=true")
	}

	if s.CFELRecordID != "SOL-12345" {
		t.Fatalf("unexpected CFEL record: %s", s.CFELRecordID)
	}
}

func TestSettlementRejectsInvalidInvariant(t *testing.T) {
	_, err := New(
		"SET-002",
		"solana-devnet",
		"SOL",
		"source",
		"destination",
		"fee-wallet",
		1000,
		1001,
	)

	if err == nil {
		t.Fatal("expected fee > gross to be rejected")
	}
}

func TestSettlementRejectsWrongLifecycle(t *testing.T) {
	s, err := New(
		"SET-003",
		"solana-devnet",
		"SOL",
		"source",
		"destination",
		"fee-wallet",
		1000,
		1,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.MarkVerified("SOL-1"); err == nil {
		t.Fatal("expected direct verification to be rejected")
	}
}
