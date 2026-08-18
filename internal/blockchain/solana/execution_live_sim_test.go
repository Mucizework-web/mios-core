package solana

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gagliardetto/solana-go"
)

func TestLiveSOLTransferSimulation(t *testing.T) {
	if os.Getenv("MIOS_LIVE_SIMULATION") != "1" {
		t.Skip("set MIOS_LIVE_SIMULATION=1 to run live Solana simulation")
	}

	rpcURL := os.Getenv("MIOS_SOLANA_RPC")
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}
	if os.Getenv("MIOS_ALLOW_MAINNET") != "1" && (strings.Contains(rpcURL, "mainnet") || strings.Contains(rpcURL, "mainnet-beta")) {
		t.Skip("mainnet RPC blocked; set MIOS_ALLOW_MAINNET=1 to enable")
	}

	key, err := solana.NewRandomPrivateKey()
	if err != nil {
		t.Fatal(err)
	}

	gateway := New(rpcURL)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	blockhash, err := gateway.LatestBlockhash(ctx)
	if err != nil {
		t.Fatal(err)
	}

	plan := TransferPlan{
		From:      key.PublicKey().String(),
		To:        key.PublicKey().String(),
		Lamports:  1,
		Blockhash: blockhash.Blockhash,
	}

	built, err := BuildSOLTransfer(plan)
	if err != nil {
		t.Fatal(err)
	}

	signed, err := SignSOLTransfer(built, key)
	if err != nil {
		t.Fatal(err)
	}

	result, err := SimulateSOLTransfer(ctx, rpcURL, signed.Transaction)

	t.Logf("RPC: %s", rpcURL)
	t.Logf("Blockhash: %s", blockhash.Blockhash)
	t.Logf("Units: %d", result.Units)
	t.Logf("Logs: %v", result.Logs)

	if err != nil {
		t.Logf("EXPECTED SIMULATION RESULT: %v", err)
	}
}
