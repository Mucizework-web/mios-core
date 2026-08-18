package pipeline

import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/mios-platform/mios/internal/blockchain/idl"
	"github.com/mios-platform/mios/internal/blockchain/solana"
)

type InstructionDecode struct {
	ProgramID     string `json:"programId"`
	Instruction   string `json:"instruction"`
	Discriminator string `json:"discriminator"`
	Matched       bool   `json:"matched"`
}

func DecodeSolanaInstruction(
	instruction solana.TransactionInstruction,
	registry idl.Registry,
) InstructionDecode {
	result := InstructionDecode{
		ProgramID: instruction.ProgramID,
	}

	program := registry.Find(instruction.ProgramID)
	if program == nil {
		result.Instruction = "UNKNOWN_INSTRUCTION"
		return result
	}

	raw, err := decodeBase58(instruction.Data)
	if err != nil || len(raw) < 8 {
		result.Instruction = "UNKNOWN_INSTRUCTION"
		return result
	}

	discriminator := raw[:8]
	result.Discriminator = hex.EncodeToString(discriminator)

	match := program.FindInstruction(discriminator)
	if match == nil {
		result.Instruction = "UNKNOWN_INSTRUCTION"
		return result
	}

	result.Instruction = match.Name
	result.Matched = true

	return result
}

func decodeBase58(input string) ([]byte, error) {
	if input == "" {
		return nil, errors.New("empty base58 input")
	}

	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

	bytes := []byte{0}

	for _, c := range input {
		index := -1

		for i, a := range alphabet {
			if rune(a) == c {
				index = i
				break
			}
		}

		if index < 0 {
			return nil, fmt.Errorf("invalid base58 character: %q", c)
		}

		carry := index

		for i := range bytes {
			value := int(bytes[len(bytes)-1-i])*58 + carry
			bytes[len(bytes)-1-i] = byte(value)
			carry = value >> 8
		}

		for carry > 0 {
			bytes = append([]byte{byte(carry)}, bytes...)
			carry >>= 8
		}
	}

	leading := 0
	for leading < len(input) && input[leading] == '1' {
		leading++
	}

	if leading > 0 {
		prefix := make([]byte, leading)
		bytes = append(prefix, bytes...)
	}

	if len(bytes) == 1 && bytes[0] == 0 {
		return []byte{}, nil
	}

	return bytes, nil
}
