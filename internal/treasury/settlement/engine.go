package settlement

import "fmt"

func New(
	id string,
	network string,
	asset string,
	source string,
	destination string,
	feeRecipient string,
	grossAmount uint64,
	feeAmount uint64,
) (Settlement, error) {
	if id == "" {
		return Settlement{}, fmt.Errorf("settlement id is required")
	}
	if network == "" {
		return Settlement{}, fmt.Errorf("network is required")
	}
	if asset == "" {
		return Settlement{}, fmt.Errorf("asset is required")
	}
	if source == "" {
		return Settlement{}, fmt.Errorf("source is required")
	}
	if destination == "" {
		return Settlement{}, fmt.Errorf("destination is required")
	}
	if feeRecipient == "" {
		return Settlement{}, fmt.Errorf("fee recipient is required")
	}
	if grossAmount == 0 {
		return Settlement{}, fmt.Errorf("gross amount must be greater than zero")
	}
	if feeAmount > grossAmount {
		return Settlement{}, fmt.Errorf(
			"fee amount %d exceeds gross amount %d",
			feeAmount,
			grossAmount,
		)
	}

	return Settlement{
		ID:           id,
		Network:      network,
		Asset:        asset,
		Source:       source,
		Destination:  destination,
		FeeRecipient: feeRecipient,
		GrossAmount:  grossAmount,
		FeeAmount:    feeAmount,
		NetAmount:    grossAmount - feeAmount,
		Status:       StatusPlanned,
		Verified:     false,
	}, nil
}

func (s Settlement) Validate() error {
	if s.ID == "" {
		return fmt.Errorf("settlement id is required")
	}
	if s.Network == "" {
		return fmt.Errorf("network is required")
	}
	if s.Asset == "" {
		return fmt.Errorf("asset is required")
	}
	if s.Source == "" {
		return fmt.Errorf("source is required")
	}
	if s.Destination == "" {
		return fmt.Errorf("destination is required")
	}
	if s.FeeRecipient == "" {
		return fmt.Errorf("fee recipient is required")
	}
	if s.GrossAmount == 0 {
		return fmt.Errorf("gross amount must be greater than zero")
	}
	if s.FeeAmount > s.GrossAmount {
		return fmt.Errorf("fee exceeds gross amount")
	}
	if s.NetAmount != s.GrossAmount-s.FeeAmount {
		return fmt.Errorf(
			"settlement invariant violated: gross - fee != net",
		)
	}

	return nil
}

func (s *Settlement) MarkSubmitted(signature string) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if signature == "" {
		return fmt.Errorf("signature is required")
	}

	s.Signature = signature
	s.Status = StatusSubmitted

	return nil
}

func (s *Settlement) MarkFinalized(slot uint64) error {
	if s.Status != StatusSubmitted {
		return fmt.Errorf(
			"cannot finalize settlement from status %s",
			s.Status,
		)
	}
	if s.Signature == "" {
		return fmt.Errorf("cannot finalize without signature")
	}
	if slot == 0 {
		return fmt.Errorf("finalized settlement requires slot")
	}

	s.Slot = slot
	s.Status = StatusFinalized

	return nil
}

func (s *Settlement) MarkVerified(cfelRecordID string) error {
	if s.Status != StatusFinalized {
		return fmt.Errorf(
			"cannot verify settlement from status %s",
			s.Status,
		)
	}
	if s.Signature == "" {
		return fmt.Errorf("verified settlement requires signature")
	}
	if s.Slot == 0 {
		return fmt.Errorf("verified settlement requires slot")
	}
	if cfelRecordID == "" {
		return fmt.Errorf("CFEL record ID is required")
	}

	s.CFELRecordID = cfelRecordID
	s.Verified = true
	s.Status = StatusVerified

	return nil
}
