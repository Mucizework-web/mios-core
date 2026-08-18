package governance

import (
	"os"
	"strings"
	"testing"
)

func TestCheckSquadsV4ReadinessMissingConfig(t *testing.T) {
	_ = os.Unsetenv("MIOS_SQUADS_PROGRAM_ID")
	_ = os.Unsetenv("MIOS_SQUADS_RPC")
	_ = os.Unsetenv("MIOS_SQUADS_VAULT")
	_ = os.Unsetenv("MIOS_SQUADS_THRESHOLD")

	ready := CheckSquadsV4Readiness()
	if ready.Ready {
		t.Fatal("expected Squads not ready")
	}
	if ready.Reason == "" {
		t.Fatal("expected non-empty reason")
	}
}

func TestProposeFailsWhenNotReady(t *testing.T) {
	_ = os.Unsetenv("MIOS_SQUADS_PROGRAM_ID")

	p := Proposal{ID: "TEST-1", Network: "solana-devnet"}
	if err := p.Propose(); err == nil {
		t.Fatal("expected proposal to fail when not ready")
	}
}

func TestProposeReturnsNotImplemented(t *testing.T) {
	_ = os.Setenv("MIOS_SQUADS_PROGRAM_ID", SquadsV4ProgramID)
	_ = os.Setenv("MIOS_SQUADS_RPC", "https://api.devnet.solana.com")
	_ = os.Setenv("MIOS_SQUADS_VAULT", "vault1111111111111111111111111111111")
	_ = os.Setenv("MIOS_SQUADS_THRESHOLD", "2")
	defer func() {
		_ = os.Unsetenv("MIOS_SQUADS_PROGRAM_ID")
		_ = os.Unsetenv("MIOS_SQUADS_RPC")
		_ = os.Unsetenv("MIOS_SQUADS_VAULT")
		_ = os.Unsetenv("MIOS_SQUADS_THRESHOLD")
	}()

	p := Proposal{ID: "TEST-1", Network: "solana-devnet"}
	err := p.Propose()
	if err == nil {
		t.Fatal("expected not implemented error")
	}
	if !strings.Contains(err.Error(), "not yet implemented") {
		t.Fatalf("expected not implemented message, got %v", err)
	}
}

func TestE33ReportAllNotReady(t *testing.T) {
	_ = os.Unsetenv("MIOS_SQUADS_PROGRAM_ID")
	_ = os.Unsetenv("MIOS_SQUADS_RPC")
	_ = os.Unsetenv("MIOS_SQUADS_VAULT")
	_ = os.Unsetenv("MIOS_SQUADS_THRESHOLD")

	report := E33Report()
	for field, fs := range report {
		if !strings.Contains(fs.Status, "NOT_READY") {
			t.Fatalf("field %s expected NOT_READY, got %s", field, fs.Status)
		}
		if fs.Value != "" {
			t.Fatalf("field %s must not contain fabricated value", field)
		}
	}
}
