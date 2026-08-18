package cfel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/mios-platform/mios/internal/verification"
)

type Record struct {
	EvidenceID string `json:"evidenceId"`
	Truth      string `json:"truth"`
	RecordHash string `json:"recordHash"`
	Locked     bool   `json:"locked"`
	Slot       uint64 `json:"slot"`
}

func (r Record) Validate() error {
	if r.EvidenceID == "" {
		return errors.New("CFEL evidence ID is required")
	}

	if r.Truth == "" {
		return errors.New("CFEL truth is required")
	}

	if r.RecordHash == "" {
		return errors.New("CFEL record hash is required")
	}

	if !r.Locked {
		return errors.New("CFEL record is not locked")
	}

	return nil
}

func FromEvidence(e verification.Evidence) (Record, error) {
	if e.State != verification.Verified && e.State != verification.Locked {
		return Record{}, errors.New("CFEL: evidence must be VERIFIED before recording")
	}

	raw, err := json.Marshal(e)
	if err != nil {
		return Record{}, err
	}

	sum := sha256.Sum256(raw)

	return Record{
		EvidenceID: e.ID,
		Truth:      e.Reference,
		RecordHash: hex.EncodeToString(sum[:]),
		Locked:     true,
		Slot:       e.Slot,
	}, nil
}
