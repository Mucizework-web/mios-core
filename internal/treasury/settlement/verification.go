package settlement

import (
	"fmt"

	"github.com/mios-platform/mios/internal/cfel"
	"github.com/mios-platform/mios/internal/verification"
)

type VerificationBinding struct {
	Evidence verification.Evidence `json:"evidence"`
	CFEL     cfel.Record           `json:"cfel"`
}

func BindVerification(
	s *Settlement,
	evidence verification.Evidence,
	record cfel.Record,
) error {
	if s == nil {
		return fmt.Errorf("settlement is required")
	}

	if err := s.Validate(); err != nil {
		return fmt.Errorf("validate settlement: %w", err)
	}

	if evidence.Reference == "" {
		return fmt.Errorf("verification reference is required")
	}

	if evidence.State != verification.Verified {
		return fmt.Errorf(
			"evidence is not verified: %s",
			evidence.State,
		)
	}

	if record.EvidenceID == "" {
		return fmt.Errorf("CFEL evidence ID is required")
	}

	if record.Truth == "" {
		return fmt.Errorf("CFEL truth is required")
	}

	if record.RecordHash == "" {
		return fmt.Errorf("CFEL record hash is required")
	}

	if !record.Locked {
		return fmt.Errorf("CFEL record is not locked")
	}

	if record.EvidenceID != evidence.ID {
		return fmt.Errorf(
			"CFEL evidence mismatch: record=%s evidence=%s",
			record.EvidenceID,
			evidence.ID,
		)
	}

	if record.Truth != evidence.Reference {
		return fmt.Errorf("CFEL truth does not match evidence reference")
	}

	if s.Signature == "" {
		s.Signature = evidence.Reference
	}

	if s.Signature != evidence.Reference {
		return fmt.Errorf(
			"settlement signature mismatch: settlement=%s evidence=%s",
			s.Signature,
			evidence.Reference,
		)
	}

	if s.Slot == 0 {
		return fmt.Errorf("settlement slot is required")
	}

	if s.Status != StatusFinalized {
		return fmt.Errorf("cannot bind verification from status %s", s.Status)
	}

	if err := s.MarkVerified(record.EvidenceID); err != nil {
		return fmt.Errorf("mark settlement verified: %w", err)
	}

	return nil
}
