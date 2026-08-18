package governance

import (
	"encoding/binary"
	"fmt"

	"github.com/gagliardetto/solana-go"
)

// Squads V4 PDA türetme fonksiyonları.
// Kaynak: https://github.com/Squads-Protocol/v4/blob/main/sdk/multisig/src/pda.ts

var (
	seedPrefix          = []byte("multisig")
	seedProgramConfig   = []byte("program_config")
	seedMultisig        = []byte("multisig")
	seedVault           = []byte("vault")
	seedTransaction     = []byte("transaction")
	seedProposal        = []byte("proposal")
	seedEphemeralSigner = []byte("ephemeral_signer")
)

// SquadsProgramID, canonical Squads V4 program public key'dir.
func SquadsProgramID() solana.PublicKey {
	return solana.MustPublicKeyFromBase58(SquadsV4ProgramID)
}

// GetProgramConfigPda, global program config PDA'sını türetir.
func GetProgramConfigPda() (solana.PublicKey, uint8, error) {
	return solana.FindProgramAddress([][]byte{
		seedPrefix,
		seedProgramConfig,
	}, SquadsProgramID())
}

// GetMultisigPda, createKey (genellikle creator'in public key'i) ve
// program ID'den multisig PDA'sını türetir.
func GetMultisigPda(createKey solana.PublicKey) (solana.PublicKey, uint8, error) {
	return solana.FindProgramAddress([][]byte{
		seedPrefix,
		seedMultisig,
		createKey[:],
	}, SquadsProgramID())
}

// GetVaultPda, multisig PDA ve authority index'ten vault PDA'sını türetir.
func GetVaultPda(multisigPda solana.PublicKey, index uint8) (solana.PublicKey, uint8, error) {
	return solana.FindProgramAddress([][]byte{
		seedPrefix,
		multisigPda[:],
		seedVault,
		{index},
	}, SquadsProgramID())
}

// GetTransactionPda, multisig PDA ve transaction index'ten transaction PDA'sını türetir.
func GetTransactionPda(multisigPda solana.PublicKey, index uint64) (solana.PublicKey, uint8, error) {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, index)
	return solana.FindProgramAddress([][]byte{
		seedPrefix,
		multisigPda[:],
		seedTransaction,
		b,
	}, SquadsProgramID())
}

// GetProposalPda, multisig PDA ve transaction index'ten proposal PDA'sını türetir.
func GetProposalPda(multisigPda solana.PublicKey, transactionIndex uint64) (solana.PublicKey, uint8, error) {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, transactionIndex)
	return solana.FindProgramAddress([][]byte{
		seedPrefix,
		multisigPda[:],
		seedTransaction,
		b,
		seedProposal,
	}, SquadsProgramID())
}

// GetEphemeralSignerPda, transaction PDA ve ephemeral signer index'ten
// ephemeral signer PDA'sını türetir.
func GetEphemeralSignerPda(transactionPda solana.PublicKey, index uint8) (solana.PublicKey, uint8, error) {
	return solana.FindProgramAddress([][]byte{
		seedPrefix,
		transactionPda[:],
		seedEphemeralSigner,
		{index},
	}, SquadsProgramID())
}

// PublicKeyFromString, base58 string'i solana.PublicKey'e çevirir.
func PublicKeyFromString(s string) (solana.PublicKey, error) {
	pk, err := solana.PublicKeyFromBase58(s)
	if err != nil {
		return solana.PublicKey{}, fmt.Errorf("invalid public key %s: %w", s, err)
	}
	return pk, nil
}
