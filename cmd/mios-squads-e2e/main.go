package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/gagliardetto/solana-go"
	solanarpc "github.com/mios-platform/mios/internal/blockchain/solana"
	"github.com/mios-platform/mios/internal/governance"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	if err := run(ctx); err != nil {
		out := map[string]any{"status": "NOT_READY", "error": err.Error()}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	rpcURL := os.Getenv("SOLANA_RPC_URL")
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}

	configDir := os.ExpandEnv("$HOME/.config/solana")
	creator, err := solanarpc.LoadSOLPrivateKey(configDir + "/id.json")
	if err != nil {
		return fmt.Errorf("creator keypair: %w", err)
	}
	createKey, err := solanarpc.LoadSOLPrivateKey(configDir + "/id_createkey.json")
	if err != nil {
		return fmt.Errorf("createkey keypair: %w", err)
	}
	memberB, err := solanarpc.LoadSOLPrivateKey(configDir + "/id_member_b.json")
	if err != nil {
		return fmt.Errorf("memberB keypair: %w", err)
	}

	gateway := solanarpc.New(rpcURL)

	bh, err := gateway.LatestBlockhash(ctx)
	if err != nil {
		return fmt.Errorf("latest blockhash: %w", err)
	}
	recent, err := solana.HashFromBase58(bh.Blockhash)
	if err != nil {
		return fmt.Errorf("parse blockhash: %w", err)
	}

	plan := governance.MultisigCreatePlan{
		Creator:         creator,
		CreateKey:       createKey,
		MemberB:         memberB.PublicKey(),
		Threshold:       2,
		TimeLock:        0,
		RecentBlockhash: recent,
	}

	tx, err := governance.BuildMultisigCreateV2(ctx, gateway, plan)
	if err != nil {
		return fmt.Errorf("build multisigCreateV2: %w", err)
	}

	_, err = governance.SignMultisigCreateV2(tx, creator, createKey)
	if err != nil {
		return fmt.Errorf("sign: %w", err)
	}

	// SIMULATE
	sim, err := solanarpc.SimulateSOLTransfer(ctx, rpcURL, tx)
	if err != nil {
		return fmt.Errorf("simulation: %w", err)
	}

	// Broadcast yalnızca simulation başarılıysa
	if sim.Err != nil {
		out := map[string]any{
			"status":           "SIMULATION_FAILED",
			"creator":          creator.PublicKey().String(),
			"create_key":       createKey.PublicKey().String(),
			"member_b":         memberB.PublicKey().String(),
			"multisig_pda":     "",
			"simulation_error": sim.Err.Error(),
			"simulation_logs":  sim.Logs,
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
		return nil
	}

	// BROADCAST
	sig, err := solanarpc.BroadcastSOLTransfer(ctx, rpcURL, &solanarpc.SignedTransfer{Transaction: tx})
	if err != nil {
		return fmt.Errorf("broadcast: %w", err)
	}

	// VERIFY
	slot, err := solanarpc.VerifySOLTransaction(ctx, rpcURL, sig)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}

	multisigPda, _, _ := governance.GetMultisigPda(createKey.PublicKey())
	info, err := gateway.Account(ctx, multisigPda.String())
	if err != nil {
		return fmt.Errorf("fetch multisig pda: %w", err)
	}

	out := map[string]any{
		"status":         "P0_MULTISIG_CREATED",
		"signature":      sig,
		"slot":           slot,
		"multisig_pda":   multisigPda.String(),
		"multisig_exists": info.Exists,
		"multisig_lamports": info.Lamports,
		"creator":        creator.PublicKey().String(),
		"member_b":       memberB.PublicKey().String(),
		"create_key":     createKey.PublicKey().String(),
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
	return nil
}
