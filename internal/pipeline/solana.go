package pipeline

import (
	"github.com/mios-platform/mios/internal/blockchain/solana"
	"github.com/mios-platform/mios/internal/cfel"
	"github.com/mios-platform/mios/internal/verification"
)

type SolanaVerificationResult struct {
	Inspection solana.TransactionInspection `json:"inspection"`
	Evidence   verification.Evidence        `json:"evidence"`
	CFEL       cfel.Record                  `json:"cfel"`
}

func VerifySolanaTransaction(
	inspection solana.TransactionInspection,
) (SolanaVerificationResult, error) {

	evidence := verification.FromSolanaTransaction(
		inspection.Signature,
		inspection.Slot,
		inspection.Finalized,
		inspection.Success,
	)

	record, err := cfel.FromEvidence(evidence)
	if err != nil {
		return SolanaVerificationResult{
			Inspection: inspection,
			Evidence:   evidence,
		}, err
	}

	return SolanaVerificationResult{
		Inspection: inspection,
		Evidence:   evidence,
		CFEL:       record,
	}, nil
}
