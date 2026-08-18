package incident

import (
	"os"
	"testing"
)

func TestHandleUnauthorizedTransaction(t *testing.T) {
	_ = os.Setenv("MIOS_ALLOW_MAINNET", "0")
	_ = os.Unsetenv("MIOS_INCIDENT_RECOVER")

	report, err := Handle(UnauthorizedTransaction)
	if err != nil {
		t.Fatalf("handle: %v", err)
	}
	if !report.Frozen {
		t.Fatal("incident must freeze execution")
	}
	if len(report.Steps) != 5 {
		t.Fatalf("expected 5 steps, got %d", len(report.Steps))
	}
	if report.Steps[0].Phase != "DETECT" {
		t.Fatalf("first step must be DETECT, got %s", report.Steps[0].Phase)
	}
	if report.AuditHash == "" {
		t.Fatal("audit hash must not be empty")
	}
}
