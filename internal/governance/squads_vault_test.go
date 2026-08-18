package governance

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/gagliardetto/solana-go"
)

func TestSerializeVaultTransactionMessageGolden(t *testing.T) {
	vault := solana.NewWallet().PublicKey()
	destination := solana.NewWallet().PublicKey()
	system := solana.SystemProgramID

	lamports := uint64(1)
	transferData := make([]byte, 8)
	binary.LittleEndian.PutUint64(transferData, lamports)

	msg := SerializeVaultTransactionMessage(
		1, // numSigners
		1, // numWritableSigners
		1, // numWritableNonSigners
		[]solana.PublicKey{vault, destination, system},
		[]MultisigCompiledInstruction{
			{ProgramIdIndex: 2, AccountIndexes: []uint8{0, 1}, Data: transferData},
		},
		nil,
	)

	if len(msg) == 0 {
		t.Fatal("empty message")
	}

	// İlk 3 byte: numSigners, numWritableSigners, numWritableNonSigners
	if msg[0] != 1 || msg[1] != 1 || msg[2] != 1 {
		t.Fatalf("unexpected header: %x", msg[:3])
	}

	// accountKeys SmallVec<u8, Pubkey> length = 3
	if msg[3] != 3 {
		t.Fatalf("unexpected account key count: %d", msg[3])
	}

	// instructions SmallVec<u8, _> length = 1
	// 3 header + 1 len + 3*32 keys = 100
	offset := 3 + 1 + 3*32
	if msg[offset] != 1 {
		t.Fatalf("unexpected instruction count: %d", msg[offset])
	}
}

func TestVaultTransactionMessageSDKMatch(t *testing.T) {
	multisigPda := solana.MustPublicKeyFromBase58("CcqFpQSkpSDQytG6dGzPCACuk8H1byKRGEoPyZMdQHsx")
	vaultPda, _, _ := GetVaultPda(multisigPda, 0)
	destination := solana.MustPublicKeyFromBase58("dev2JBjyB5CshoGsiJCwzdmJYiEUwAXMdqDR7txoFBJ")
	system := solana.SystemProgramID

	// SystemProgram.transfer instruction data: u32 instruction enum (2) + u64 lamports (1).
	transferData := make([]byte, 4+8)
	binary.LittleEndian.PutUint32(transferData[0:4], 2)
	binary.LittleEndian.PutUint64(transferData[4:12], 1)

	msg := SerializeVaultTransactionMessage(
		1, // numSigners
		1, // numWritableSigners
		1, // numWritableNonSigners
		[]solana.PublicKey{vaultPda, destination, system},
		[]MultisigCompiledInstruction{
			{ProgramIdIndex: 2, AccountIndexes: []uint8{0, 1}, Data: transferData},
		},
		nil,
	)

	expectedBase64 := "AQEBA/d/if5LheHDssUYPElBNPggJs9v1CSPDoNTcgg4gWw9CWPHYRJJhETi7lPjvZ8nNT3cmy1fy/MhQ5jYJ7wiiE0AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAECAgABDAACAAAAAQAAAAAAAAAA"
	expectedSHA256 := "2f8c097921f0ceaa9eef3b8026efd03d6541d0f21239bd9a0278dbac5da71d26"

	gotBase64 := base64.StdEncoding.EncodeToString(msg)
	if gotBase64 != expectedBase64 {
		t.Fatalf("base64 mismatch:\n got: %s\n want: %s", gotBase64, expectedBase64)
	}

	sha := sha256.Sum256(msg)
	gotSHA := fmt.Sprintf("%x", sha[:])
	if gotSHA != expectedSHA256 {
		t.Fatalf("sha256 mismatch: got %s want %s", gotSHA, expectedSHA256)
	}
}

func TestBuildVaultTransactionCreate(t *testing.T) {
	multisig := solana.NewWallet().PublicKey()
	transaction := solana.NewWallet().PublicKey()
	creator := solana.NewWallet().PrivateKey
	rentPayer := solana.NewWallet().PrivateKey

	plan := VaultTransactionCreatePlan{
		MultisigPda:        multisig,
		TransactionPda:     transaction,
		VaultIndex:         0,
		EphemeralSigners:   0,
		TransactionMessage: []byte{0x01, 0x02, 0x03},
		Creator:            creator,
		RentPayer:          rentPayer,
		RecentBlockhash:    solana.MustHashFromBase58("11111111111111111111111111111111"),
	}

	tx, err := BuildVaultTransactionCreate(plan)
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

	disc := inst.Data[:8]
	expected := VaultTransactionCreateDiscriminator()
	if !bytes.Equal(disc, expected) {
		t.Fatalf("discriminator mismatch: %x vs %x", disc, expected)
	}
}

func TestBuildVaultTransactionExecute(t *testing.T) {
	multisig := solana.NewWallet().PublicKey()
	proposal := solana.NewWallet().PublicKey()
	transaction := solana.NewWallet().PublicKey()
	member := solana.NewWallet().PrivateKey

	feePayer := solana.NewWallet().PrivateKey
	plan := VaultTransactionExecutePlan{
		MultisigPda:     multisig,
		ProposalPda:     proposal,
		TransactionPda:  transaction,
		Member:          member,
		FeePayer:        feePayer,
		RecentBlockhash: solana.MustHashFromBase58("11111111111111111111111111111111"),
	}

	tx, err := BuildVaultTransactionExecute(plan)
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

	disc := inst.Data[:8]
	expected := VaultTransactionExecuteDiscriminator()
	if !bytes.Equal(disc, expected) {
		t.Fatalf("discriminator mismatch: %x vs %x", disc, expected)
	}
}
