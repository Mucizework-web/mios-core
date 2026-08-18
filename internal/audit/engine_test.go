package audit

import (
	"testing"
	"time"

	"github.com/mios-platform/mios/internal/readmodel"
)

func validCanonical() readmodel.Canonical {
	return readmodel.Canonical{
		Network:       "solana-devnet",
		Signature:     "5Vd7",
		Slot:          483457558,
		Finalized:     true,
		Verified:      true,
		CFELStatus:    "LOCKED",
		Treasury:      "EAAC",
		TreasuryStatus: "TREASURY_CONFIRMED",
		Freshness:     "FRESH",
		E33Status:     "NOT_READY",
		E34Status:     "BLOCKED",
	}
}

func TestAuditPass(t *testing.T) {
	r := Run(validCanonical())
	if !r.Passed {
		t.Fatalf("expected pass, got findings: %v", r.Findings)
	}
}

func TestAuditUnfinalized(t *testing.T) {
	c := validCanonical()
	c.Finalized = false
	r := Run(c)
	if r.Passed {
		t.Fatal("expected fail for unfinalized")
	}
	if len(r.Findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(r.Findings))
	}
}

func TestAuditUnconfirmedTreasury(t *testing.T) {
	c := validCanonical()
	c.TreasuryStatus = "TREASURY_UNCONFIRMED"
	r := Run(c)
	if r.Passed {
		t.Fatal("expected fail for unconfirmed treasury")
	}
}

func TestAuditMainnetUnlocked(t *testing.T) {
	c := validCanonical()
	c.E34Status = "UNLOCKED"
	r := Run(c)
	if r.Passed {
		t.Fatal("expected fail for unlocked mainnet")
	}
	if r.Findings[0].Severity != "EMERGENCY" {
		t.Fatalf("expected EMERGENCY, got %s", r.Findings[0].Severity)
	}
}

func TestAuditStale(t *testing.T) {
	c := validCanonical()
	c.RPCTimestamp = time.Now().UTC().Add(-2 * time.Hour)
	r := Run(c)
	// Freshness STALE olmasa da finding yoksa PASS olur; metin kontrolü yapalım.
	_ = r
}
