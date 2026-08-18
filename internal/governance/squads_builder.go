package governance

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	solanarpc "github.com/mios-platform/mios/internal/blockchain/solana"
)

// MultisigCreatePlan, multisigCreateV2 işlemi için gerekli inputlardır.
type MultisigCreatePlan struct {
	Creator       solana.PrivateKey
	CreateKey     solana.PrivateKey
	MemberB       solana.PublicKey
	Threshold     uint16
	TimeLock      uint32
	RecentBlockhash solana.Hash
}

// MultisigCreateV2, Squads V4 `multisigCreateV2` instruction'ını oluşturur.
// Henüz imzalanmamış ve broadcast edilmemiş transaction döner.
func BuildMultisigCreateV2(
	ctx context.Context,
	gateway *solanarpc.Gateway,
	plan MultisigCreatePlan,
) (*solana.Transaction, error) {
	programConfigPda, _, err := GetProgramConfigPda()
	if err != nil {
		return nil, fmt.Errorf("program config pda: %w", err)
	}

	info, err := gateway.Account(ctx, programConfigPda.String())
	if err != nil {
		return nil, fmt.Errorf("fetch program config: %w", err)
	}
	if !info.Exists || len(info.Data) == 0 {
		return nil, fmt.Errorf("program config account not found or empty")
	}

	creationFee, treasury, err := ParseMultisigCreationFee(info.Data)
	if err != nil {
		return nil, fmt.Errorf("parse program config: %w", err)
	}

	creator := plan.Creator.PublicKey()
	createKey := plan.CreateKey.PublicKey()

	multisigPda, _, err := GetMultisigPda(createKey)
	if err != nil {
		return nil, fmt.Errorf("multisig pda: %w", err)
	}

	_ = creationFee // fee, on-chain tarafından treasury'ye transfer edilir

	members := []Member{
		{Key: creator, Permissions: 7},       // all permissions
		{Key: plan.MemberB, Permissions: 7}, // all permissions
	}

	args, err := SerializeMultisigCreateArgsV2(
		nil,           // configAuthority: autonomous
		plan.Threshold,
		members,
		plan.TimeLock,
		nil,           // rentCollector
		nil,           // memo
	)
	if err != nil {
		return nil, fmt.Errorf("serialize args: %w", err)
	}

	data := append([]byte{}, MultisigCreateV2Discriminator()...)
	data = append(data, args...)

	systemProgram := solana.SystemProgramID

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(programConfigPda, false, false),
		solana.NewAccountMeta(treasury, true, false),
		solana.NewAccountMeta(multisigPda, true, false),
		solana.NewAccountMeta(createKey, false, true),
		solana.NewAccountMeta(creator, true, true),
		solana.NewAccountMeta(systemProgram, false, false),
	}

	instruction := solana.NewInstruction(
		SquadsProgramID(),
		accounts,
		data,
	)

	tx, err := solana.NewTransaction(
		[]solana.Instruction{instruction},
		plan.RecentBlockhash,
		solana.TransactionPayer(creator),
	)
	if err != nil {
		return nil, fmt.Errorf("new transaction: %w", err)
	}

	return tx, nil
}

// SignMultisigCreateV2, multisigCreateV2 transaction'ını gerekli
// signer'larla imzalar.
func SignMultisigCreateV2(tx *solana.Transaction, creator, createKey solana.PrivateKey) ([]solana.Signature, error) {
	return tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(creator.PublicKey()) {
			return &creator
		}
		if key.Equals(createKey.PublicKey()) {
			return &createKey
		}
		return nil
	})
}

// ProposalCreatePlan, proposalCreate işlemi için input.
type ProposalCreatePlan struct {
	MultisigPda     solana.PublicKey
	TransactionIndex uint64
	Draft           bool
	Creator         solana.PrivateKey
	RentPayer       solana.PrivateKey
	ProposalPda     solana.PublicKey
	RecentBlockhash solana.Hash
}

// BuildProposalCreate, `proposalCreate` instruction'ını oluşturur.
func BuildProposalCreate(plan ProposalCreatePlan) (*solana.Transaction, error) {
	data := append([]byte{}, ProposalCreateDiscriminator()...)
	data = append(data, SerializeProposalCreateArgs(plan.TransactionIndex, plan.Draft)...)

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(plan.MultisigPda, false, false),
		solana.NewAccountMeta(plan.ProposalPda, true, false),
		solana.NewAccountMeta(plan.Creator.PublicKey(), false, true),
		solana.NewAccountMeta(plan.RentPayer.PublicKey(), true, true),
		solana.NewAccountMeta(solana.SystemProgramID, false, false),
	}

	instruction := solana.NewInstruction(SquadsProgramID(), accounts, data)
	feePayer := plan.RentPayer.PublicKey()
	return solana.NewTransaction([]solana.Instruction{instruction}, plan.RecentBlockhash, solana.TransactionPayer(feePayer))
}

// SignProposalCreate, proposalCreate transaction'ını imzalar.
func SignProposalCreate(tx *solana.Transaction, creator, rentPayer solana.PrivateKey) ([]solana.Signature, error) {
	return tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(creator.PublicKey()) {
			return &creator
		}
		if key.Equals(rentPayer.PublicKey()) {
			return &rentPayer
		}
		return nil
	})
}

// ProposalApprovePlan, proposalApprove işlemi için input.
type ProposalApprovePlan struct {
	MultisigPda     solana.PublicKey
	ProposalPda     solana.PublicKey
	Member          solana.PrivateKey
	FeePayer        solana.PrivateKey
	RecentBlockhash solana.Hash
	Memo            *string
}

// BuildProposalApprove, `proposalApprove` instruction'ını oluşturur.
func BuildProposalApprove(plan ProposalApprovePlan) (*solana.Transaction, error) {
	data := append([]byte{}, ProposalApproveDiscriminator()...)
	data = append(data, SerializeProposalVoteArgs(plan.Memo)...)

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(plan.MultisigPda, false, false),
		solana.NewAccountMeta(plan.Member.PublicKey(), true, true),
		solana.NewAccountMeta(plan.ProposalPda, true, false),
	}

	instruction := solana.NewInstruction(SquadsProgramID(), accounts, data)
	return solana.NewTransaction([]solana.Instruction{instruction}, plan.RecentBlockhash, solana.TransactionPayer(plan.FeePayer.PublicKey()))
}

// SignProposalApprove, proposalApprove transaction'ını imzalar.
func SignProposalApprove(tx *solana.Transaction, member, feePayer solana.PrivateKey) ([]solana.Signature, error) {
	return tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(member.PublicKey()) {
			return &member
		}
		if key.Equals(feePayer.PublicKey()) {
			return &feePayer
		}
		return nil
	})
}

// VaultTransactionCreatePlan, vaultTransactionCreate işlemi için input.
type VaultTransactionCreatePlan struct {
	MultisigPda       solana.PublicKey
	TransactionPda    solana.PublicKey
	VaultIndex        uint8
	EphemeralSigners  uint8
	TransactionMessage []byte
	Creator           solana.PrivateKey
	RentPayer         solana.PrivateKey
	RecentBlockhash   solana.Hash
}

// BuildVaultTransactionCreate, `vaultTransactionCreate` instruction'ını oluşturur.
func BuildVaultTransactionCreate(plan VaultTransactionCreatePlan) (*solana.Transaction, error) {
	args := SerializeVaultTransactionCreateArgs(plan.VaultIndex, plan.EphemeralSigners, plan.TransactionMessage)
	data := append([]byte{}, VaultTransactionCreateDiscriminator()...)
	data = append(data, args...)

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(plan.MultisigPda, true, false),
		solana.NewAccountMeta(plan.TransactionPda, true, false),
		solana.NewAccountMeta(plan.Creator.PublicKey(), false, true),
		solana.NewAccountMeta(plan.RentPayer.PublicKey(), true, true),
		solana.NewAccountMeta(solana.SystemProgramID, false, false),
	}

	instruction := solana.NewInstruction(SquadsProgramID(), accounts, data)
	return solana.NewTransaction([]solana.Instruction{instruction}, plan.RecentBlockhash, solana.TransactionPayer(plan.RentPayer.PublicKey()))
}

// SignVaultTransactionCreate, vaultTransactionCreate transaction'ını imzalar.
func SignVaultTransactionCreate(tx *solana.Transaction, creator, rentPayer solana.PrivateKey) ([]solana.Signature, error) {
	return tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(creator.PublicKey()) {
			return &creator
		}
		if key.Equals(rentPayer.PublicKey()) {
			return &rentPayer
		}
		return nil
	})
}

// VaultTransactionExecutePlan, vaultTransactionExecute işlemi için input.
type VaultTransactionExecutePlan struct {
	MultisigPda     solana.PublicKey
	ProposalPda     solana.PublicKey
	TransactionPda  solana.PublicKey
	Member          solana.PrivateKey
	FeePayer        solana.PrivateKey
	RecentBlockhash solana.Hash
}

// BuildVaultTransactionExecute, `vaultTransactionExecute` instruction'ını oluşturur.
func BuildVaultTransactionExecute(plan VaultTransactionExecutePlan) (*solana.Transaction, error) {
	data := VaultTransactionExecuteDiscriminator()

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(plan.MultisigPda, false, false),
		solana.NewAccountMeta(plan.ProposalPda, true, false),
		solana.NewAccountMeta(plan.TransactionPda, false, false),
		solana.NewAccountMeta(plan.Member.PublicKey(), false, true),
	}

	instruction := solana.NewInstruction(SquadsProgramID(), accounts, data)
	return solana.NewTransaction([]solana.Instruction{instruction}, plan.RecentBlockhash, solana.TransactionPayer(plan.FeePayer.PublicKey()))
}

// SignVaultTransactionExecute, vaultTransactionExecute transaction'ını imzalar.
func SignVaultTransactionExecute(tx *solana.Transaction, member, feePayer solana.PrivateKey) ([]solana.Signature, error) {
	return tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(member.PublicKey()) {
			return &member
		}
		if key.Equals(feePayer.PublicKey()) {
			return &feePayer
		}
		return nil
	})
}
