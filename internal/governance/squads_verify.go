package governance

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	solanarpc "github.com/mios-platform/mios/internal/blockchain/solana"
)

// ProgramVerification, Squads V4 programının Devnet RPC'de mevcut ve
// executable olduğunu doğrular.
type ProgramVerification struct {
	ProgramID  string `json:"program_id"`
	Exists     bool   `json:"exists"`
	Executable bool   `json:"executable"`
	Lamports   uint64 `json:"lamports"`
	Owner      string `json:"owner"`
}

// VerifyProgram, Devnet üzerinde Squads V4 program ID'sinin varlığını
// kontrol eder.
func VerifyProgram(ctx context.Context, gateway *solanarpc.Gateway) (ProgramVerification, error) {
	info, err := gateway.Account(ctx, SquadsV4ProgramID)
	if err != nil {
		return ProgramVerification{ProgramID: SquadsV4ProgramID}, fmt.Errorf("rpc getAccountInfo: %w", err)
	}
	return ProgramVerification{
		ProgramID:  SquadsV4ProgramID,
		Exists:     info.Exists,
		Executable: info.Executable,
		Lamports:   info.Lamports,
		Owner:      info.Owner,
	}, nil
}

// PdaVerification, verilen PDA'ların türetildiğini ve Devnet'te
// mevcut olup olmadığını okur. Henüz oluşturulmamış PDAlar için
// Exists=false döner; bu E-33 için NOT_READY göstergesidir.
type PdaVerification struct {
	MultisigPda       string `json:"multisig_pda"`
	VaultPda          string `json:"vault_pda"`
	ProposalPda       string `json:"proposal_pda"`
	TransactionPda    string `json:"transaction_pda"`
	MultisigExists    bool   `json:"multisig_exists"`
	VaultExists       bool   `json:"vault_exists"`
	ProposalExists    bool   `json:"proposal_exists"`
	TransactionExists bool   `json:"transaction_exists"`
}

// VerifyPdas, örnek bir createKey ve index üzerinden PDA türetir ve
// her birinin Devnet'te varlığını sorgular. Gerçek bir multisig yoksa
// tüm Exists=false olur.
func VerifyPdas(
	ctx context.Context,
	gateway *solanarpc.Gateway,
	createKey string,
	vaultIndex uint8,
	txIndex uint64,
) (PdaVerification, error) {
	ck, err := PublicKeyFromString(createKey)
	if err != nil {
		return PdaVerification{}, fmt.Errorf("create key: %w", err)
	}

	multisigPda, _, err := GetMultisigPda(ck)
	if err != nil {
		return PdaVerification{}, fmt.Errorf("derive multisig pda: %w", err)
	}

	vaultPda, _, err := GetVaultPda(multisigPda, vaultIndex)
	if err != nil {
		return PdaVerification{}, fmt.Errorf("derive vault pda: %w", err)
	}

	txPda, _, err := GetTransactionPda(multisigPda, txIndex)
	if err != nil {
		return PdaVerification{}, fmt.Errorf("derive transaction pda: %w", err)
	}

	proposalPda, _, err := GetProposalPda(multisigPda, txIndex)
	if err != nil {
		return PdaVerification{}, fmt.Errorf("derive proposal pda: %w", err)
	}

	info, err := gateway.Account(ctx, multisigPda.String())
	multisigExists := err == nil && info.Exists

	info, err = gateway.Account(ctx, vaultPda.String())
	vaultExists := err == nil && info.Exists

	info, err = gateway.Account(ctx, txPda.String())
	txExists := err == nil && info.Exists

	info, err = gateway.Account(ctx, proposalPda.String())
	proposalExists := err == nil && info.Exists

	return PdaVerification{
		MultisigPda:       multisigPda.String(),
		VaultPda:          vaultPda.String(),
		ProposalPda:       proposalPda.String(),
		TransactionPda:    txPda.String(),
		MultisigExists:    multisigExists,
		VaultExists:       vaultExists,
		ProposalExists:    proposalExists,
		TransactionExists: txExists,
	}, nil
}

// IsPdaOffCurve, Solana ed25519 eğrisinde olup olmadığını kontrol eder.
// PDA'lar zorunlu olarak eğri dışındadır.
func IsPdaOffCurve(pda solana.PublicKey) bool {
	return !solana.IsOnCurve(pda[:])
}
