package guard

import (
	"errors"
	"testing"
)

func TestGuardAllow(t *testing.T) {
	p := Policy{AllowedDestinations: []string{"dest"}, AllowedPrograms: []string{"prog"}, AllowedSigners: []string{"signer"}, MaxAmount: 1000}
	params := Params{Destination: "dest", ProgramID: "prog", Signers: []string{"signer"}, Amount: 100, BlockhashFresh: true, RPCIsPrivate: true}
	if p.Assess(params) != Allow {
		t.Fatalf("expected ALLOW")
	}
}

func TestGuardMEVDeny(t *testing.T) {
	p := Policy{RequirePrivateRPC: true}
	params := Params{RPCIsPrivate: false}
	if p.Assess(params) != Deny {
		t.Fatalf("expected DENY for public RPC")
	}
}

func TestGuardUnknown(t *testing.T) {
	p := Policy{AllowedDestinations: []string{"dest"}}
	params := Params{Destination: "dest", UnknownAccounts: []string{"x"}}
	if p.Assess(params) != Unknown {
		t.Fatalf("expected UNKNOWN")
	}
}

func TestGuardInvalidDestination(t *testing.T) {
	p := Policy{AllowedDestinations: []string{"dest"}}
	params := Params{Destination: "other"}
	if p.Assess(params) != Deny {
		t.Fatalf("expected DENY for invalid destination")
	}
}

func TestGuardUnauthorizedSigner(t *testing.T) {
	p := Policy{AllowedSigners: []string{"allowed"}}
	params := Params{Signers: []string{"other"}}
	if p.Assess(params) != Deny {
		t.Fatalf("expected DENY for unauthorized signer")
	}
}

func TestGuardSimulationFailure(t *testing.T) {
	p := Policy{}
	params := Params{SimulationErr: errors.New("sim failed")}
	if p.Assess(params) != Deny {
		t.Fatalf("expected DENY for simulation failure")
	}
}
