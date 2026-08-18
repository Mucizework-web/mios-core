package governance

import (
	"context"
	"fmt"

	"github.com/gagliardetto/solana-go"
	solanarpc "github.com/mios-platform/mios/internal/blockchain/solana"
)

// SquadsV4Adapter, MIOS governance katmanı ile Squads V4 programı
// arasındaki read-only adapter'dır. Henüz on-chain execution
// yapılmamaktadır.
type SquadsV4Adapter struct {
	gateway *solanarpc.Gateway
}

// NewSquadsV4Adapter, yeni bir adapter oluşturur.
func NewSquadsV4Adapter(gateway *solanarpc.Gateway) *SquadsV4Adapter {
	return &SquadsV4Adapter{gateway: gateway}
}

// DiscoverProgram, program ID'nin RPC'de varlığını doğrular.
func (a *SquadsV4Adapter) DiscoverProgram(ctx context.Context) (ProgramVerification, error) {
	return VerifyProgram(ctx, a.gateway)
}

// DiscoverPdas, örnek bir createKey için PDA türetir ve varlığını
// kontrol eder.
func (a *SquadsV4Adapter) DiscoverPdas(
	ctx context.Context,
	createKey string,
	vaultIndex uint8,
	txIndex uint64,
) (PdaVerification, error) {
	return VerifyPdas(ctx, a.gateway, createKey, vaultIndex, txIndex)
}

// DeriveMultisig, verilen createKey'den multisig PDA'sı türetir.
func (a *SquadsV4Adapter) DeriveMultisig(createKey string) (solana.PublicKey, uint8, error) {
	ck, err := PublicKeyFromString(createKey)
	if err != nil {
		return solana.PublicKey{}, 0, err
	}
	return GetMultisigPda(ck)
}

// DeriveVault, multisig PDA ve index'ten vault PDA'sı türetir.
func (a *SquadsV4Adapter) DeriveVault(multisigPda string, index uint8) (solana.PublicKey, uint8, error) {
	pk, err := PublicKeyFromString(multisigPda)
	if err != nil {
		return solana.PublicKey{}, 0, err
	}
	return GetVaultPda(pk, index)
}

// Status, E-33 gate'inin mevcut durumunu özetler.
func (a *SquadsV4Adapter) Status(ctx context.Context) (map[string]any, error) {
	pv, err := a.DiscoverProgram(ctx)
	if err != nil {
		return nil, fmt.Errorf("program discovery: %w", err)
	}

	// MIOS INTERNAL SECURITY POLICY: ayrı kategori; teknik execution
	// path'i bloke etmez. Broadcast öncesinde ayrıca kontrol edilir.
	sec := CheckSecurityProtocol()

	return map[string]any{
		"program_id":             SquadsV4ProgramID,
		"program_exists":         pv.Exists,
		"program_executable":     pv.Executable,
		"program_owner":          pv.Owner,
		"program_lamports":       pv.Lamports,
		"pda_derivation_ready":   true,
		"mios_security_protocol": sec,
		"e33_status":             "NOT_READY",
		"reason":                 "real multisig PDA has not been created",
	}, nil
}
