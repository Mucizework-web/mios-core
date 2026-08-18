package guard

import (
	"fmt"
)

type Result string

const (
	Allow   Result = "ALLOW"
	Deny    Result = "DENY"
	Unknown Result = "UNKNOWN"
)

type Policy struct {
	AllowedDestinations []string
	AllowedPrograms     []string
	AllowedSigners      []string
	MaxAmount           uint64
	RequirePrivateRPC   bool
	RequireSimulation   bool
	RequireFreshBlockhash bool
}

type Params struct {
	Destination       string
	ProgramID         string
	Signers           []string
	Amount            uint64
	SimulationErr     error
	BlockhashFresh    bool
	RPCIsPrivate      bool
	UnknownAccounts   []string
}

func (p Policy) Contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func (p Policy) Assess(params Params) Result {
	if params.SimulationErr != nil {
		return Deny
	}

	if p.RequireSimulation && params.SimulationErr != nil {
		return Deny
	}

	if p.RequirePrivateRPC && !params.RPCIsPrivate {
		return Deny
	}

	if p.RequireFreshBlockhash && !params.BlockhashFresh {
		return Deny
	}

	if len(p.AllowedDestinations) > 0 && !p.Contains(p.AllowedDestinations, params.Destination) {
		return Deny
	}

	if len(p.AllowedPrograms) > 0 && !p.Contains(p.AllowedPrograms, params.ProgramID) {
		return Deny
	}

	for _, s := range params.Signers {
		if len(p.AllowedSigners) > 0 && !p.Contains(p.AllowedSigners, s) {
			return Deny
		}
	}

	if p.MaxAmount > 0 && params.Amount > p.MaxAmount {
		return Deny
	}

	if len(params.UnknownAccounts) > 0 {
		return Unknown
	}

	return Allow
}

func Explain(r Result, params Params) string {
	switch r {
	case Allow:
		return fmt.Sprintf("guard ALLOW: destination=%s amount=%d program=%s", params.Destination, params.Amount, params.ProgramID)
	case Deny:
		return fmt.Sprintf("guard DENY: destination=%s amount=%d program=%s", params.Destination, params.Amount, params.ProgramID)
	case Unknown:
		return fmt.Sprintf("guard UNKNOWN: destination=%s amount=%d program=%s", params.Destination, params.Amount, params.ProgramID)
	default:
		return fmt.Sprintf("guard UNDEFINED: %s", r)
	}
}
