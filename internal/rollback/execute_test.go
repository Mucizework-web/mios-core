package rollback

import (
	"os"
	"testing"
)

func TestExecuteDefault(t *testing.T) {
	_ = os.Unsetenv("SOLANA_KEYPAIR_PATH")
	_ = os.Unsetenv("MIOS_PRODUCTION_SIGNER")
	_ = os.Unsetenv("MIOS_SOLANA_RPC")
	_ = os.Unsetenv("SOLANA_RPC_URL")
	_ = os.Unsetenv("SOLANA_PRIVATE_RPC_URL")

	report, err := Execute()
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if report.PlanID == "" {
		t.Fatal("plan id must not be empty")
	}
	if report.AuditHash == "" {
		t.Fatal("audit hash must not be empty")
	}
	if len(report.Steps) == 0 {
		t.Fatal("expected rollback steps")
	}
}
