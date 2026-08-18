package governance

import (
	"testing"

	"github.com/gagliardetto/solana-go"
)

func TestBuildProposalCreate(t *testing.T) {
	multisig := solana.NewWallet().PublicKey()
	proposal := solana.NewWallet().PublicKey()
	creator := solana.NewWallet().PrivateKey
	rentPayer := solana.NewWallet().PrivateKey

	plan := ProposalCreatePlan{
		MultisigPda:      multisig,
		TransactionIndex: 1,
		Draft:            false,
		Creator:          creator,
		RentPayer:        rentPayer,
		ProposalPda:      proposal,
		RecentBlockhash:  solana.MustHashFromBase58("11111111111111111111111111111111"),
	}

	tx, err := BuildProposalCreate(plan)
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	if len(tx.Message.Instructions) != 1 {
		t.Fatalf("expected 1 instruction, got %d", len(tx.Message.Instructions))
	}

	inst := tx.Message.Instructions[0]
	programID := tx.Message.AccountKeys[inst.ProgramIDIndex]
	if !programID.Equals(SquadsProgramID()) {
		t.Fatalf("unexpected program id: %s", programID)
	}

	if len(inst.Data) < 8 {
		t.Fatalf("instruction data too short: %d", len(inst.Data))
	}

	disc := inst.Data[:8]
	expected := ProposalCreateDiscriminator()
	for i := range disc {
		if disc[i] != expected[i] {
			t.Fatalf("discriminator mismatch")
		}
	}
}

func TestBuildProposalApprove(t *testing.T) {
	multisig := solana.NewWallet().PublicKey()
	proposal := solana.NewWallet().PublicKey()
	member := solana.NewWallet().PrivateKey

	feePayer := solana.NewWallet().PrivateKey
	plan := ProposalApprovePlan{
		MultisigPda:     multisig,
		ProposalPda:     proposal,
		Member:          member,
		FeePayer:        feePayer,
		RecentBlockhash: solana.MustHashFromBase58("11111111111111111111111111111111"),
	}

	tx, err := BuildProposalApprove(plan)
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	if len(tx.Message.Instructions) != 1 {
		t.Fatalf("expected 1 instruction, got %d", len(tx.Message.Instructions))
	}

	inst := tx.Message.Instructions[0]
	programID := tx.Message.AccountKeys[inst.ProgramIDIndex]
	if !programID.Equals(SquadsProgramID()) {
		t.Fatalf("unexpected program id: %s", programID)
	}

	if len(inst.Data) < 8 {
		t.Fatalf("instruction data too short: %d", len(inst.Data))
	}

	disc := inst.Data[:8]
	expected := ProposalApproveDiscriminator()
	for i := range disc {
		if disc[i] != expected[i] {
			t.Fatalf("discriminator mismatch")
		}
	}
}
