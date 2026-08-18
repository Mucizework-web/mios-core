package solana

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
)

type TransferPlan struct {
	From      string
	To        string
	Lamports  uint64
	Blockhash string
}

type BuiltTransfer struct {
	Plan        TransferPlan
	Transaction *solana.Transaction
}

type SignedTransfer struct {
	Plan        TransferPlan
	Transaction *solana.Transaction
	Signatures  []solana.Signature
	Raw         []byte
}

func BuildSOLTransfer(plan TransferPlan) (*BuiltTransfer, error) {
	if plan.From == "" {
		return nil, fmt.Errorf("fee payer is required")
	}
	if plan.To == "" {
		return nil, fmt.Errorf("destination is required")
	}
	if plan.Lamports == 0 {
		return nil, fmt.Errorf("lamports must be greater than zero")
	}
	if plan.Blockhash == "" {
		return nil, fmt.Errorf("recent blockhash is required")
	}

	from, err := solana.PublicKeyFromBase58(plan.From)
	if err != nil {
		return nil, fmt.Errorf("invalid fee payer: %w", err)
	}

	to, err := solana.PublicKeyFromBase58(plan.To)
	if err != nil {
		return nil, fmt.Errorf("invalid destination: %w", err)
	}

	instruction := system.NewTransferInstruction(
		plan.Lamports,
		from,
		to,
	).Build()

	tx, err := solana.NewTransaction(
		[]solana.Instruction{instruction},
		solana.MustHashFromBase58(plan.Blockhash),
		solana.TransactionPayer(from),
	)
	if err != nil {
		return nil, fmt.Errorf("build transaction: %w", err)
	}

	return &BuiltTransfer{
		Plan:        plan,
		Transaction: tx,
	}, nil
}

func SignSOLTransfer(
	built *BuiltTransfer,
	privateKey solana.PrivateKey,
) (*SignedTransfer, error) {
	if built == nil || built.Transaction == nil {
		return nil, fmt.Errorf("built transaction is required")
	}

	if err := privateKey.Validate(); err != nil {
		return nil, fmt.Errorf("invalid signer: %w", err)
	}

	if privateKey.PublicKey().String() != built.Plan.From {
		return nil, fmt.Errorf("signer does not match fee payer")
	}

	signatures, err := built.Transaction.Sign(
		func(key solana.PublicKey) *solana.PrivateKey {
			if key.Equals(privateKey.PublicKey()) {
				return &privateKey
			}
			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("sign transaction: %w", err)
	}

	raw, err := built.Transaction.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("serialize signed transaction: %w", err)
	}

	return &SignedTransfer{
		Plan:        built.Plan,
		Transaction: built.Transaction,
		Signatures:  signatures,
		Raw:         raw,
	}, nil
}

type SimulationResult struct {
	Logs  []string
	Units uint64
	Err   error
}

func SimulateSOLTransfer(
	ctx context.Context,
	rpcURL string,
	tx *solana.Transaction,
) (SimulationResult, error) {
	if tx == nil {
		return SimulationResult{}, fmt.Errorf("transaction is required")
	}

	if rpcURL == "" {
		return SimulationResult{}, fmt.Errorf("rpc URL is required")
	}

	client := rpc.New(rpcURL)

	result, err := client.SimulateTransactionWithOpts(ctx, tx, &rpc.SimulateTransactionOpts{
		SigVerify:              true,
		Commitment:             rpc.CommitmentFinalized,
		ReplaceRecentBlockhash: false,
	})
	if err != nil {
		return SimulationResult{}, fmt.Errorf("simulate transaction: %w", err)
	}

	if result == nil || result.Value == nil {
		return SimulationResult{}, fmt.Errorf("simulation returned no result")
	}

	out := SimulationResult{
		Logs: result.Value.Logs,
	}

	if result.Value.UnitsConsumed != nil {
		out.Units = *result.Value.UnitsConsumed
	}

	if result.Value.Err != nil {
		out.Err = fmt.Errorf("simulation transaction error: %v", result.Value.Err)
		return out, out.Err
	}

	return out, nil
}

func ValidateSOLFeePayer(
	ctx context.Context,
	gateway *Gateway,
	feePayer string,
	requiredLamports uint64,
) (AccountInfo, error) {
	if gateway == nil {
		return AccountInfo{}, fmt.Errorf("gateway is required")
	}
	if feePayer == "" {
		return AccountInfo{}, fmt.Errorf("fee payer is required")
	}
	if requiredLamports == 0 {
		return AccountInfo{}, fmt.Errorf("required lamports must be greater than zero")
	}

	account, err := gateway.Account(ctx, feePayer)
	if err != nil {
		return AccountInfo{}, fmt.Errorf("fee payer account lookup: %w", err)
	}

	if !account.Exists {
		return AccountInfo{}, fmt.Errorf("fee payer account does not exist")
	}

	if account.Lamports < requiredLamports {
		return AccountInfo{}, fmt.Errorf(
			"insufficient fee payer balance: have=%d required=%d",
			account.Lamports,
			requiredLamports,
		)
	}

	return account, nil
}

func BroadcastSOLTransfer(
	ctx context.Context,
	rpcURL string,
	signed *SignedTransfer,
) (string, error) {
	if signed == nil || signed.Transaction == nil {
		return "", fmt.Errorf("signed transaction is required")
	}
	if rpcURL == "" {
		return "", fmt.Errorf("rpc URL is required")
	}

	client := rpc.New(rpcURL)

	signature, err := client.SendTransaction(ctx, signed.Transaction)
	if err != nil {
		return "", fmt.Errorf("send transaction: %w", err)
	}

	return signature.String(), nil
}

func LoadSOLPrivateKey(path string) (solana.PrivateKey, error) {
	if path == "" {
		return solana.PrivateKey{}, fmt.Errorf("keypair path is required")
	}

	key, err := solana.PrivateKeyFromSolanaKeygenFile(path)
	if err != nil {
		return solana.PrivateKey{}, fmt.Errorf("load signer keypair: %w", err)
	}

	if err := key.Validate(); err != nil {
		return solana.PrivateKey{}, fmt.Errorf("invalid signer keypair: %w", err)
	}

	return key, nil
}

func isRPCRateLimitError(err error) bool {
	if err == nil {
		return false
	}

	msg := strings.ToLower(err.Error())

	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "too many requests") ||
		strings.Contains(msg, "rate limit")
}
func VerifySOLTransaction(
	ctx context.Context,
	rpcURL string,
	signature string,
) (uint64, error) {
	if signature == "" {
		return 0, fmt.Errorf("transaction signature is required")
	}
	if rpcURL == "" {
		return 0, fmt.Errorf("rpc URL is required")
	}

	sig, err := solana.SignatureFromBase58(signature)
	if err != nil {
		return 0, fmt.Errorf("invalid transaction signature: %w", err)
	}

	client := rpc.New(rpcURL)

	// Solana status propagation is asynchronous.
	// Do not reject a freshly submitted transaction merely because
	// it is not yet visible in the status cache.
	deadline := time.NewTimer(45 * time.Second)
	defer deadline.Stop()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	var statusFound bool

	for {
		statuses, err := client.GetSignatureStatuses(ctx, true, sig)
		if err != nil {
			return 0, fmt.Errorf("get signature status: %w", err)
		}

		if statuses != nil &&
			len(statuses.Value) > 0 &&
			statuses.Value[0] != nil {

			statusFound = true
			status := statuses.Value[0]

			if status.Err != nil {
				return 0, fmt.Errorf(
					"transaction failed on-chain: %v",
					status.Err,
				)
			}

			if string(status.ConfirmationStatus) == "finalized" {
				break
			}
		}

		select {
		case <-ctx.Done():
			return 0, fmt.Errorf(
				"finalized verification cancelled: %w",
				ctx.Err(),
			)
		case <-deadline.C:
			if !statusFound {
				return 0, fmt.Errorf(
					"transaction status not found after finalization wait",
				)
			}
			return 0, fmt.Errorf(
				"transaction did not reach finalized status within 45s",
			)
		case <-ticker.C:
		}
	}

	// Independently fetch the finalized transaction.
	txDeadline := time.NewTimer(15 * time.Second)
	defer txDeadline.Stop()

	txTicker := time.NewTicker(1 * time.Second)
	defer txTicker.Stop()

	for {
		tx, err := client.GetTransaction(
			ctx,
			sig,
			&rpc.GetTransactionOpts{
				Commitment: rpc.CommitmentFinalized,
			},
		)

		if err == nil && tx != nil {
			if tx.Meta == nil {
				return 0, fmt.Errorf(
					"finalized transaction has no metadata",
				)
			}

			if tx.Meta.Err != nil {
				return 0, fmt.Errorf(
					"transaction meta.err is not nil: %v",
					tx.Meta.Err,
				)
			}

			return tx.Slot, nil
		}

		select {
		case <-ctx.Done():
			return 0, fmt.Errorf(
				"finalized transaction verification cancelled: %w",
				ctx.Err(),
			)
		case <-txDeadline.C:
			if err != nil {
				return 0, fmt.Errorf(
					"get finalized transaction: %w",
					err,
				)
			}
			return 0, fmt.Errorf(
				"finalized transaction not found",
			)
		case <-txTicker.C:
		}
	}
}

type SOLExecutionResult struct {
	Signature string
	Slot      uint64
}

func ExecuteSOLTransfer(
	ctx context.Context,
	rpcURL string,
	built *BuiltTransfer,
	privateKey solana.PrivateKey,
) (*SOLExecutionResult, error) {
	if built == nil || built.Transaction == nil {
		return nil, fmt.Errorf("built transaction is required")
	}

	// 1. Sign
	signed, err := SignSOLTransfer(built, privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign transfer: %w", err)
	}

	// 2. Simulation gate
	if _, err := SimulateSOLTransfer(ctx, rpcURL, signed.Transaction); err != nil {
		return nil, fmt.Errorf("simulation gate rejected transaction: %w", err)
	}

	// 3. Broadcast
	signature, err := SendSOLTransfer(ctx, rpcURL, signed)
	if err != nil {
		return nil, fmt.Errorf("broadcast transfer: %w", err)
	}

	if signature == "" {
		return nil, fmt.Errorf("broadcast returned empty signature")
	}

	// 4. Finalized verification gate
	slot, err := VerifySOLTransaction(ctx, rpcURL, signature)
	if err != nil {
		return nil, fmt.Errorf("finalized verification failed: %w", err)
	}

	return &SOLExecutionResult{
		Signature: signature,
		Slot:      slot,
	}, nil
}

func SendSOLTransfer(
	ctx context.Context,
	rpcURL string,
	signed *SignedTransfer,
) (string, error) {
	if signed == nil || signed.Transaction == nil {
		return "", fmt.Errorf("signed transaction is required")
	}
	if rpcURL == "" {
		return "", fmt.Errorf("rpc URL is required")
	}

	client := rpc.New(rpcURL)

	signature, err := client.SendTransaction(ctx, signed.Transaction)
	if err != nil {
		return "", fmt.Errorf("send transaction: %w", err)
	}

	if signature.IsZero() {
		return "", fmt.Errorf("broadcast returned zero signature")
	}

	return signature.String(), nil
}

// SimulateSOLTransferUnsigned, imza gerektirmeden gercek RPC uzerinde
// transaction simulasyonu yapar. Para gondermez, yalnizca okuma/simulasyon kaniti uretir.
// Bu fonksiyon production signer gerektirmez; E34-07 dry-run evidence icin kullanilir.
func SimulateSOLTransferUnsigned(
	ctx context.Context,
	rpcURL string,
	plan TransferPlan,
) (SimulationResult, error) {
	if rpcURL == "" {
		return SimulationResult{}, fmt.Errorf("rpc URL is required")
	}

	built, err := BuildSOLTransfer(plan)
	if err != nil {
		return SimulationResult{}, fmt.Errorf("build transfer: %w", err)
	}

	client := rpc.New(rpcURL)
	result, err := client.SimulateTransactionWithOpts(ctx, built.Transaction, &rpc.SimulateTransactionOpts{
		SigVerify:              false,
		Commitment:             rpc.CommitmentFinalized,
		ReplaceRecentBlockhash: true,
	})
	if err != nil {
		return SimulationResult{}, fmt.Errorf("simulate transaction: %w", err)
	}

	if result == nil || result.Value == nil {
		return SimulationResult{}, fmt.Errorf("simulation returned no result")
	}

	out := SimulationResult{
		Logs: result.Value.Logs,
	}

	if result.Value.UnitsConsumed != nil {
		out.Units = *result.Value.UnitsConsumed
	}

	if result.Value.Err != nil {
		out.Err = fmt.Errorf("simulation transaction error: %v", result.Value.Err)
		return out, out.Err
	}

	return out, nil
}
