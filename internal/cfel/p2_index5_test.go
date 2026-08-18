package cfel

import (
        "testing"

        "github.com/mios-platform/mios/internal/verification"
)

func TestP2Index5EvidenceToCFEL(t *testing.T) {
        signature := "3wr452gigB2igi9mdTTxpgiWG2NBV2eHHoq88uD9Bz6CNnJLJsMR6prsLvEXbG4kYhHeEqy72MsTBb4EfPNjHPrJ"

        evidence := verification.FromSolanaTransaction(
                signature,
                484491899,
                true,
                true,
        )

        if evidence.ID != "SOL-484491899" {
                t.Fatalf("unexpected evidence ID: %s", evidence.ID)
        }

        if evidence.State != verification.Verified {
                t.Fatalf("expected VERIFIED, got %s", evidence.State)
        }

        if evidence.Reference != signature {
                t.Fatalf("unexpected reference: %s", evidence.Reference)
        }

        record, err := FromEvidence(evidence)
        if err != nil {
                t.Fatalf("FromEvidence: %v", err)
        }

        if err := record.Validate(); err != nil {
                t.Fatalf("CFEL validation: %v", err)
        }

        if record.EvidenceID != "SOL-484491899" {
                t.Fatalf("unexpected CFEL evidence ID: %s", record.EvidenceID)
        }

        if record.Truth != signature {
                t.Fatalf("unexpected CFEL truth: %s", record.Truth)
        }

        if !record.Locked {
                t.Fatal("expected CFEL record to be locked")
        }

        if record.RecordHash == "" {
                t.Fatal("expected CFEL record hash")
        }
}
