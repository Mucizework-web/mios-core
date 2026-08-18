package pipeline

import (
	"github.com/mios-platform/mios/internal/blockchain/idl"
	"github.com/mios-platform/mios/internal/blockchain/solana"
)

type IDLMatch struct {
	ProgramID string       `json:"programId"`
	Program   *idl.Program `json:"program,omitempty"`
}

func ResolveIDL(
	inspection solana.TransactionInspection,
	registry idl.Registry,
) []IDLMatch {

	var matches []IDLMatch

	for _, txProgram := range inspection.Programs {
		program := registry.Find(txProgram.ProgramID)

		matches = append(matches, IDLMatch{
			ProgramID: txProgram.ProgramID,
			Program:   program,
		})
	}

	return matches
}
