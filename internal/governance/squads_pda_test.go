package governance

import (
	"testing"

	"github.com/gagliardetto/solana-go"
)

func TestPdaDerivationOffCurve(t *testing.T) {
	createKey := solana.MustPublicKeyFromBase58("EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu")
	multisigPda, _, err := GetMultisigPda(createKey)
	if err != nil {
		t.Fatalf("multisig pda: %v", err)
	}
	if solana.IsOnCurve(multisigPda[:]) {
		t.Fatal("multisig PDA must be off curve")
	}

	vaultPda, _, err := GetVaultPda(multisigPda, 0)
	if err != nil {
		t.Fatalf("vault pda: %v", err)
	}
	if solana.IsOnCurve(vaultPda[:]) {
		t.Fatal("vault PDA must be off curve")
	}

	txPda, _, err := GetTransactionPda(multisigPda, 0)
	if err != nil {
		t.Fatalf("transaction pda: %v", err)
	}
	if solana.IsOnCurve(txPda[:]) {
		t.Fatal("transaction PDA must be off curve")
	}

	proposalPda, _, err := GetProposalPda(multisigPda, 0)
	if err != nil {
		t.Fatalf("proposal pda: %v", err)
	}
	if solana.IsOnCurve(proposalPda[:]) {
		t.Fatal("proposal PDA must be off curve")
	}
}

func TestPdaDerivationDeterministic(t *testing.T) {
	createKey := solana.MustPublicKeyFromBase58("EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu")
	a, _, err := GetMultisigPda(createKey)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	b, _, err := GetMultisigPda(createKey)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if a != b {
		t.Fatal("multisig PDA not deterministic")
	}
}
