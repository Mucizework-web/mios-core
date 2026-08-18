package verification

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type State string

const (
	Observed  State = "OBSERVED"
	Pending   State = "PENDING"
	Finalized State = "FINALIZED"
	Verified  State = "VERIFIED"
	Locked    State = "LOCKED"
)

type Evidence struct {
	ID        string `json:"id"`
	Network   string `json:"network"`
	Reference string `json:"reference"`
	State     State  `json:"state"`
	Hash      string `json:"hash,omitempty"`
}

func FromSolanaTransaction(signature string, slot uint64, finalized bool, success bool) Evidence {
	state := Observed

	if finalized {
		state = Finalized
	}

	if finalized && success {
		state = Verified
	}

	raw, _ := json.Marshal(struct {
		Network   string `json:"network"`
		Reference string `json:"reference"`
		Slot      uint64 `json:"slot"`
		State     State  `json:"state"`
	}{
		Network:   "solana",
		Reference: signature,
		Slot:      slot,
		State:     state,
	})

	sum := sha256.Sum256(raw)

	return Evidence{
		ID:        fmt.Sprintf("SOL-%d", slot),
		Network:   "solana",
		Reference: signature,
		State:     state,
		Hash:      hex.EncodeToString(sum[:]),
	}
}
