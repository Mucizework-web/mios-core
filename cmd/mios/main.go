package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mios-platform/mios/internal/audit"
	"github.com/mios-platform/mios/internal/blockchain/idl"
	"github.com/mios-platform/mios/internal/blockchain/solana"
	"github.com/mios-platform/mios/internal/cfel"
	"github.com/mios-platform/mios/internal/economics"
	"github.com/mios-platform/mios/internal/economics/mqi"
	epanel "github.com/mios-platform/mios/internal/economics/panel"
	"github.com/mios-platform/mios/internal/governance"
	"github.com/mios-platform/mios/internal/incident"
	"github.com/mios-platform/mios/internal/monitoring"
	mpanel "github.com/mios-platform/mios/internal/panel"
	"github.com/mios-platform/mios/internal/pipeline"
	"github.com/mios-platform/mios/internal/readmodel"
	"github.com/mios-platform/mios/internal/rollback"
	"github.com/mios-platform/mios/internal/verification"
	"github.com/mios-platform/mios/internal/wallet"
)

func main() {
	if len(os.Args) >= 2 {
		switch os.Args[1] {
		case "economics":
			runEconomics(os.Args[2:])
			return
		case "readmodel":
			runReadModel(os.Args[2:])
			return
		case "audit":
			runAudit(os.Args[2:])
			return
		case "discover":
			runDiscover(os.Args[2:])
			return
		case "panel":
			runPanel(os.Args[2:])
			return
		case "squads":
			runSquads(os.Args[2:])
			return
		case "settlement":
			runSettlement(os.Args[2:])
			return
		case "payment":
			if len(os.Args) >= 3 && os.Args[2] == "execute" {
				runPaymentExecute(os.Args[3:])
				return
			}
		case "health", "status":
			runHealth(os.Args[2:])
			return
		case "wallets":
			runWallets(os.Args[2:])
			return
		case "incident-drill":
			runIncidentDrill(os.Args[2:])
			return
		case "rollback-drill":
			runRollbackDrill(os.Args[2:])
			return
		case "vault-verify":
			runVaultVerify(os.Args[2:])
			return
		case "simulate":
			runSimulate(os.Args[2:])
			return
		}
	}
	if len(os.Args) >= 3 &&
		os.Args[1] == "payment" &&
		os.Args[2] == "execute" {
		runPaymentExecute(os.Args[3:])
		return
	}
	rpc := os.Getenv("MIOS_SOLANA_RPC")
	if rpc == "" {
		rpc = os.Getenv("SOLANA_RPC_URL")
	}
	if rpc == "" {
		rpc = "https://api.devnet.solana.com"
	}
	if os.Getenv("MIOS_ALLOW_MAINNET") != "1" && (strings.Contains(rpc, "mainnet") || strings.Contains(rpc, "mainnet-beta")) {
		fmt.Fprintln(os.Stderr, "ERROR: mainnet RPC detected while MIOS_ALLOW_MAINNET != 1")
		os.Exit(1)
	}

	signature := os.Getenv("MIOS_TX_SIGNATURE")
	if signature == "" {
		fmt.Fprintln(os.Stderr, "ERROR: MIOS_TX_SIGNATURE is required; refusing demo/fallback verification")
		os.Exit(1)
	}

	gateway := solana.New(rpc)

	network := os.Getenv("MIOS_NETWORK")
	if network == "" {
		network = "solana-devnet"
	}
	fmt.Println("========================================")
	fmt.Println("MIOS REAL VERIFICATION")
	fmt.Println("========================================")
	fmt.Printf("Network:   %s\n", network)
	fmt.Printf("RPC:       %s\n", rpc)
	fmt.Printf("Signature: %s\n", signature)

	inspection, err := gateway.Transaction(context.Background(), signature)
	if err != nil {
		fmt.Printf("\nRPC ERROR: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n--- TRANSACTION ---")
	fmt.Printf("Signature: %s\n", inspection.Signature)
	fmt.Printf("Slot:      %d\n", inspection.Slot)
	fmt.Printf("Finalized: %t\n", inspection.Finalized)
	fmt.Printf("Success:   %t\n", inspection.Success)

	registry := idl.Default()

	fmt.Println("\n--- PROGRAMS / IDL ---")

	for _, program := range inspection.Programs {
		fmt.Printf("Program ID: %s\n", program.ProgramID)

		p := registry.Find(program.ProgramID)
		if p == nil {
			fmt.Println("IDL:        UNKNOWN")
			continue
		}

		fmt.Println("IDL:        FOUND")
		fmt.Printf("Program:    %s\n", p.Name)
		fmt.Printf("Network:    %s\n", p.Network)
		fmt.Printf("Version:    %s\n", p.Version)
	}

	fmt.Println("\n--- INSTRUCTIONS ---")

	for _, instruction := range inspection.Instructions {
		decoded := pipeline.DecodeSolanaInstruction(
			instruction,
			registry,
		)

		fmt.Printf("Program:       %s\n", decoded.ProgramID)
		fmt.Printf("Instruction:   %s\n", decoded.Instruction)
		fmt.Printf("Discriminator: %s\n", decoded.Discriminator)
		fmt.Printf("Matched:       %t\n\n", decoded.Matched)
	}

	result, err := pipeline.VerifySolanaTransaction(inspection)
	if err != nil {
		fmt.Printf("\nCFEL REJECTED: %v\n", err)
		fmt.Printf("Evidence: %s\n", result.Evidence.State)
		os.Exit(1)
	}

	fmt.Println("--- EVIDENCE ---")
	fmt.Printf("ID:        %s\n", result.Evidence.ID)
	fmt.Printf("State:     %s\n", result.Evidence.State)
	fmt.Printf("Hash:      %s\n", result.Evidence.Hash)

	fmt.Println("\n--- CFEL ---")
	fmt.Printf("Evidence:  %s\n", result.CFEL.EvidenceID)
	fmt.Printf("Truth:     %s\n", result.CFEL.Truth)
	fmt.Printf("Hash:      %s\n", result.CFEL.RecordHash)
	fmt.Printf("Locked:    %t\n", result.CFEL.Locked)

	fmt.Println("\n========================================")
	fmt.Println("MIOS VERIFICATION COMPLETE")
	fmt.Println("========================================")
}

func runPaymentExecute(args []string) {
	var to string
	var lamports uint64
	var broadcast bool

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--to":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "ERROR: --to requires an address")
				os.Exit(1)
			}
			to = args[i+1]
			i++

		case "--lamports":
			if i+1 >= len(args) {
				fmt.Fprintln(os.Stderr, "ERROR: --lamports requires a value")
				os.Exit(1)
			}

			value, err := strconv.ParseUint(args[i+1], 10, 64)
			if err != nil || value == 0 {
				fmt.Fprintln(os.Stderr, "ERROR: invalid --lamports")
				os.Exit(1)
			}

			lamports = value
			i++

		case "--broadcast":
			broadcast = true
		}
	}

	if to == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --to is required")
		os.Exit(1)
	}

	if lamports == 0 {
		fmt.Fprintln(os.Stderr, "ERROR: --lamports must be greater than zero")
		os.Exit(1)
	}

	rpcURL := os.Getenv("SOLANA_RPC_URL")
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}
	if os.Getenv("MIOS_ALLOW_MAINNET") != "1" && (strings.Contains(rpcURL, "mainnet") || strings.Contains(rpcURL, "mainnet-beta")) {
		fmt.Fprintln(os.Stderr, "ERROR: mainnet RPC detected while MIOS_ALLOW_MAINNET != 1")
		os.Exit(1)
	}

	keyPath := os.Getenv("SOLANA_KEYPAIR_PATH")
	if keyPath == "" {
		keyPath = os.ExpandEnv("$HOME/.config/solana/id.json")
	}

	privateKey, err := solana.LoadSOLPrivateKey(keyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: signer: %v\n", err)
		os.Exit(1)
	}

	from := privateKey.PublicKey().String()

	gateway := solana.New(rpcURL)

	account, err := solana.ValidateSOLFeePayer(
		context.Background(),
		gateway,
		from,
		lamports,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: fee payer validation: %v\n", err)
		os.Exit(1)
	}

	blockhash, err := gateway.LatestBlockhash(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: latest blockhash: %v\n", err)
		os.Exit(1)
	}

	plan := solana.TransferPlan{
		From:      from,
		To:        to,
		Lamports:  lamports,
		Blockhash: blockhash.Blockhash,
	}

	built, err := solana.BuildSOLTransfer(plan)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: build: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("========================================")
	fmt.Println("MIOS PAYMENT EXECUTION")
	fmt.Println("========================================")
	fmt.Printf("RPC:        %s\n", rpcURL)
	fmt.Printf("Fee Payer:  %s\n", from)
	fmt.Printf("Destination:%s\n", to)
	fmt.Printf("Lamports:   %d\n", lamports)
	fmt.Printf("Balance:    %d\n", account.Lamports)
	fmt.Printf("Blockhash:  %s\n", blockhash.Blockhash)
	fmt.Printf("Broadcast:  %t\n", broadcast)

	signed, err := solana.SignSOLTransfer(built, privateKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: sign: %v\n", err)
		os.Exit(1)
	}

	simulation, err := solana.SimulateSOLTransfer(
		context.Background(),
		rpcURL,
		signed.Transaction,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "SIMULATION REJECTED: %v\n", err)
		if simulation.Err != nil {
			fmt.Fprintf(os.Stderr, "Simulation Error: %v\n", simulation.Err)
		}
		os.Exit(1)
	}

	fmt.Printf("Simulation: PASS (%d CU)\n", simulation.Units)

	if !broadcast {
		fmt.Println("DRY-RUN: transaction was NOT broadcast.")
		return
	}

	result, err := solana.ExecuteSOLTransfer(
		context.Background(),
		rpcURL,
		built,
		privateKey,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "EXECUTION FAILED: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n--- FINALIZED ---")
	fmt.Printf("Signature: %s\n", result.Signature)
	fmt.Printf("Slot:      %d\n", result.Slot)
	fmt.Println("Status:    SUCCESS")

	receipt := buildSettlementReceipt(
		result.Signature,
		plan.From,
		plan.To,
		plan.Lamports,
		result.Slot,
		true,
	)
	printSettlementReceipt(receipt)
}
func runEconomics(args []string) {
	jsonOutput := false

	for _, a := range args {
		switch a {
		case "--json":
			jsonOutput = true
		case "--help":
			fmt.Fprintln(os.Stderr, "usage: mios economics [--json]")
			fmt.Fprintln(os.Stderr, "Requires MIOS_TX_SIGNATURE and SOLANA_RPC_URL / MIOS_SOLANA_RPC")
			fmt.Fprintln(os.Stderr, "Optional: MIOS_TREASURY_ADDRESS")
			os.Exit(0)
		}
	}

	signature := os.Getenv("MIOS_TX_SIGNATURE")
	if signature == "" {
		fmt.Fprintln(os.Stderr, "ERROR: MIOS_TX_SIGNATURE is required")
		os.Exit(1)
	}

	rpcURL := os.Getenv("SOLANA_RPC_URL")
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}

	treasuryAddress := os.Getenv("MIOS_TREASURY_ADDRESS")

	ctx := context.Background()
	gateway := solana.New(rpcURL)

	obs, snapshot, score, err := economics.ObserveTransaction(ctx, gateway, signature, treasuryAddress)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ECONOMIC READMODEL REJECTED: %v\n", err)
		os.Exit(1)
	}

	if jsonOutput {
		out := struct {
			Observation           economics.Observation `json:"observation"`
			Snapshot              epanel.Snapshot       `json:"snapshot"`
			MQI                   mqi.Score             `json:"mqi"`
			Network               string                `json:"network"`
			Signature             string                `json:"signature"`
			Slot                  uint64                `json:"slot"`
			Status                string                `json:"status"`
			Source                string                `json:"source"`
			GrossVolume           uint64                `json:"gross_volume"`
			FeeRevenue            uint64                `json:"fee_revenue"`
			NetworkCost           uint64                `json:"network_cost"`
			NetRevenue            int64                 `json:"net_revenue"`
			TreasuryBalance       uint64                `json:"treasury_balance"`
			TreasuryBalanceStatus string                `json:"treasury_balance_status"`
		}{
			Observation:           obs,
			Snapshot:              snapshot,
			MQI:                   score,
			Network:               obs.Network,
			Signature:             obs.Signature,
			Slot:                  obs.Slot,
			Status:                "VERIFIED",
			Source:                "REAL SOLANA TRANSACTION",
			GrossVolume:           obs.GrossAmount,
			FeeRevenue:            obs.FeeRevenue,
			NetworkCost:           obs.NetworkCost,
			NetRevenue:            obs.NetRevenue,
			TreasuryBalance:       obs.TreasuryBalance,
			TreasuryBalanceStatus: obs.TreasuryBalanceStatus,
		}

		b, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(b))
		return
	}

	fmt.Println("========================================")
	fmt.Println("MIOS ECONOMIC READMODEL")
	fmt.Println("========================================")
	fmt.Printf("Network:    %s\n", obs.Network)
	fmt.Printf("Signature:  %s\n", obs.Signature)
	fmt.Printf("Slot:       %d\n", obs.Slot)
	fmt.Println()
	fmt.Printf("Settlement: %s\n", statusString(obs.SettlementSucceeded))
	fmt.Printf("Finalized:  %t\n", obs.Finalized)
	fmt.Printf("Verified:   %t\n", obs.Verified)
	fmt.Printf("CFEL Locked:%t\n", obs.CFELLocked)
	fmt.Println()
	fmt.Printf("Gross Volume: %d\n", obs.GrossAmount)
	fmt.Printf("Fee Revenue:  %d\n", obs.FeeRevenue)
	fmt.Printf("Network Cost: %d\n", obs.NetworkCost)
	fmt.Printf("Net Revenue:  %d\n", obs.NetRevenue)
	fmt.Println()
	switch obs.TreasuryBalanceStatus {
	case "TREASURY_CONFIRMED", "OK":
		fmt.Printf("Treasury Balance: %d (TREASURY_CONFIRMED)\n", obs.TreasuryBalance)
	case "TREASURY_UNCONFIRMED":
		fmt.Printf("Treasury Balance: %d (TREASURY_UNCONFIRMED)\n", obs.TreasuryBalance)
	default:
		fmt.Printf("Treasury Balance: TREASURY_BALANCE_UNAVAILABLE\n")
	}
	fmt.Println()
	fmt.Printf("MQI:    %d\n", snapshot.MQI)
	fmt.Printf("Risk:   %d\n", snapshot.RiskScore)
	fmt.Println()
	fmt.Println("Status:  VERIFIED")
	fmt.Println("Source:  REAL SOLANA TRANSACTION")
	fmt.Println("========================================")

	_ = score
}

func statusString(ok bool) string {
	if ok {
		return "SUCCESS"
	}
	return "FAILURE"
}

func runReadModel(args []string) {
	signature := os.Getenv("MIOS_TX_SIGNATURE")
	if signature == "" {
		fmt.Fprintln(os.Stderr, "ERROR: MIOS_TX_SIGNATURE is required")
		os.Exit(1)
	}

	rpcURL := os.Getenv("SOLANA_RPC_URL")
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}

	treasuryAddress := os.Getenv("MIOS_TREASURY_ADDRESS")

	canon, err := readmodel.Build(context.Background(), rpcURL, signature, treasuryAddress)
	if err != nil {
		fmt.Fprintf(os.Stderr, "READMODEL REJECTED: %v\n", err)
		os.Exit(1)
	}

	b, err := json.MarshalIndent(canon, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}

func runAudit(args []string) {
	signature := os.Getenv("MIOS_TX_SIGNATURE")
	if signature == "" {
		fmt.Fprintln(os.Stderr, "ERROR: MIOS_TX_SIGNATURE is required")
		os.Exit(1)
	}

	rpcURL := os.Getenv("SOLANA_RPC_URL")
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}

	treasuryAddress := os.Getenv("MIOS_TREASURY_ADDRESS")

	canon, err := readmodel.Build(context.Background(), rpcURL, signature, treasuryAddress)
	if err != nil {
		fmt.Fprintf(os.Stderr, "READMODEL REJECTED: %v\n", err)
		os.Exit(1)
	}

	report := audit.Run(canon)

	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}

func runDiscover(args []string) {
	rpcURL := os.Getenv("SOLANA_RPC_URL")
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}

	treasuryAddress := os.Getenv("MIOS_TREASURY_ADDRESS")
	if treasuryAddress == "" {
		fmt.Fprintln(os.Stderr, "ERROR: MIOS_TREASURY_ADDRESS is required")
		os.Exit(1)
	}

	gateway := solana.New(rpcURL)
	discovered, err := readmodel.Discover(context.Background(), gateway, treasuryAddress, 100)
	if err != nil {
		fmt.Fprintf(os.Stderr, "DISCOVERY FAILED: %v\n", err)
		os.Exit(1)
	}

	b, err := json.MarshalIndent(discovered, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}

func runPanel(args []string) {
	jsonOutput := false
	notVerified := false
	for _, a := range args {
		switch a {
		case "--json":
			jsonOutput = true
		case "--not-verified":
			notVerified = true
		case "--help":
			fmt.Fprintln(os.Stderr, "usage: mios panel [--json] [--not-verified]")
			os.Exit(0)
		}
	}

	panels := mpanel.Registry()
	if notVerified {
		panels = mpanel.NotVerifiedPanels()
	}

	if jsonOutput {
		b, _ := json.MarshalIndent(panels, "", "  ")
		fmt.Println(string(b))
		return
	}

	fmt.Println(mpanel.TableText(panels))
	fmt.Println("--- SOURCE AYRIMI ---")
	fmt.Println("SOLANA_RPC    : Gerçek Solana RPC okuması")
	fmt.Println("MIOS_READMODEL: MIOS canonical readmodel")
	fmt.Println("INTERNAL_LEDGER: Yerel wallet/konfigürasyon kaydı")
}

func runSquads(args []string) {
	rpcURL := os.Getenv("SOLANA_RPC_URL")
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}

	createKey := os.Getenv("MIOS_SQUADS_CREATE_KEY")
	if createKey == "" {
		createKey = os.Getenv("MIOS_TREASURY_ADDRESS")
	}
	if createKey == "" {
		fmt.Fprintln(os.Stderr, "ERROR: MIOS_SQUADS_CREATE_KEY or MIOS_TREASURY_ADDRESS required")
		os.Exit(1)
	}

	gateway := solana.New(rpcURL)
	adapter := governance.NewSquadsV4Adapter(gateway)

	status, err := adapter.Status(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "SQUADS STATUS FAILED: %v\n", err)
		os.Exit(1)
	}

	pv, err := adapter.DiscoverProgram(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "SQUADS PROGRAM DISCOVERY FAILED: %v\n", err)
		os.Exit(1)
	}

	pdas, err := adapter.DiscoverPdas(context.Background(), createKey, 0, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "SQUADS PDA DISCOVERY FAILED: %v\n", err)
		os.Exit(1)
	}

	keypairPath := os.ExpandEnv("$HOME/.config/solana/id.json")
	var signerPublicKey string
	if pk, err := solana.LoadSOLPrivateKey(keypairPath); err == nil {
		signerPublicKey = pk.PublicKey().String()
	} else {
		signerPublicKey = "unavailable"
	}

	signerBalance := "unavailable"
	if signerPublicKey != "unavailable" {
		info, _ := gateway.Account(context.Background(), signerPublicKey)
		if info.Exists {
			signerBalance = fmt.Sprintf("%d", info.Lamports)
		}
	}

	programConfigPda, _, err := governance.GetProgramConfigPda()
	if err != nil {
		fmt.Fprintf(os.Stderr, "PROGRAM CONFIG PDA ERROR: %v\n", err)
		os.Exit(1)
	}

	pcInfo, err := gateway.Account(context.Background(), programConfigPda.String())
	if err != nil {
		fmt.Fprintf(os.Stderr, "PROGRAM CONFIG FETCH ERROR: %v\n", err)
		os.Exit(1)
	}

	var programConfig map[string]any
	if pcInfo.Exists && len(pcInfo.Data) >= 32+8+32 {
		fee, treasury, _ := governance.ParseMultisigCreationFee(pcInfo.Data)
		programConfig = map[string]any{
			"pda":                   programConfigPda.String(),
			"multisig_creation_fee": fee,
			"treasury":              treasury.String(),
			"owner":                 pcInfo.Owner,
		}
	} else {
		programConfig = map[string]any{"pda": programConfigPda.String(), "error": "data unavailable"}
	}

	out := map[string]any{
		"program":          pv,
		"pdas":             pdas,
		"program_config":   programConfig,
		"signer_inventory": map[string]string{"public_key": signerPublicKey, "balance_lamports": signerBalance},
		"status":           status,
	}

	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}

func runHealth(args []string) {
	jsonOutput := false
	for _, a := range args {
		if a == "--json" {
			jsonOutput = true
		}
	}

	snap := monitoring.Collect(context.Background())

	if jsonOutput {
		b, err := json.MarshalIndent(snap, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(b))
		return
	}

	fmt.Println("========================================")
	fmt.Println("MIOS HEALTH")
	fmt.Println("========================================")
	fmt.Printf("Timestamp: %s\n", snap.Timestamp.Format("2006-01-02T15:04:05Z"))
	fmt.Printf("Overall:   %s\n", snap.Overall)
	fmt.Println("--- COMPONENTS ---")
	for _, c := range snap.Components {
		fmt.Printf("%-12s %s\n", c.Name, c.Status)
		fmt.Printf("  %s\n", c.Details)
	}
	fmt.Println("========================================")
}

func runWallets(args []string) {
	rpcURL := ""
	jsonOutput := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--rpc":
			if i+1 < len(args) {
				rpcURL = args[i+1]
				i++
			}
		case "--json":
			jsonOutput = true
		}
	}
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = os.Getenv("SOLANA_RPC_URL")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	regs, err := wallet.VerifyAll(ctx, rpcURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: verify wallets: %v\n", err)
		os.Exit(1)
	}

	if jsonOutput {
		b, err := json.MarshalIndent(regs, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(b))
		return
	}

	fmt.Println("========================================")
	fmt.Println("MIOS WALLET VERIFICATION")
	fmt.Println("========================================")
	fmt.Printf("RPC: %s\n", rpcURL)
	for key, reg := range regs {
		fmt.Printf("\n[%s] chain=%s network=%s\n", key, reg.Chain, reg.Network)
		for _, w := range reg.Wallets {
			fmt.Printf("  %-20s %s\n", w.Name, w.VerificationStatus)
			if w.Balance != nil {
				fmt.Printf("    lamports=%d\n", w.Balance.Lamports)
			}
		}
	}
	fmt.Println("========================================")
}

func runIncidentDrill(args []string) {
	typ := incident.UnauthorizedTransaction
	for _, a := range args {
		if a == "--type=RPCFailure" {
			typ = incident.RPCFailure
		}
		if a == "--type=SignerFailure" {
			typ = incident.SignerFailure
		}
		if a == "--type=UnauthorizedTransaction" {
			typ = incident.UnauthorizedTransaction
		}
	}

	report, err := incident.Handle(typ)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: incident drill: %v\n", err)
		os.Exit(1)
	}

	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}

func runRollbackDrill(args []string) {
	report, err := rollback.Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: rollback drill: %v\n", err)
		os.Exit(1)
	}

	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}

func runSimulate(args []string) {
	from := ""
	to := ""
	lamports := uint64(1)
	rpcURL := ""
	jsonOutput := false
	for i := 0; i < len(args); i++ {
		switch {
		case strings.HasPrefix(args[i], "--from="):
			from = strings.TrimPrefix(args[i], "--from=")
		case strings.HasPrefix(args[i], "--to="):
			to = strings.TrimPrefix(args[i], "--to=")
		case strings.HasPrefix(args[i], "--lamports="):
			v, err := strconv.ParseUint(strings.TrimPrefix(args[i], "--lamports="), 10, 64)
			if err != nil {
				fmt.Fprintf(os.Stderr, "ERROR: invalid lamports: %v\n", err)
				os.Exit(1)
			}
			lamports = v
		case strings.HasPrefix(args[i], "--rpc="):
			rpcURL = strings.TrimPrefix(args[i], "--rpc=")
		case args[i] == "--json":
			jsonOutput = true
		}
	}
	if from == "" {
		from = os.Getenv("MIOS_TREASURY_ADDRESS")
	}
	if to == "" {
		fmt.Fprintln(os.Stderr, "ERROR: destination address is required (--to=...)")
		os.Exit(1)
	}
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = os.Getenv("SOLANA_RPC_URL")
	}
	if rpcURL == "" {
		fmt.Fprintln(os.Stderr, "ERROR: RPC URL is required (--rpc=...)")
		os.Exit(1)
	}
	if from == "" {
		fmt.Fprintln(os.Stderr, "ERROR: from address is required (--from=...)")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	gw := solana.New(rpcURL)
	blockhash, err := gw.LatestBlockhash(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: latest blockhash: %v\n", err)
		os.Exit(1)
	}

	plan := solana.TransferPlan{
		From:      from,
		To:        to,
		Lamports:  lamports,
		Blockhash: blockhash.Blockhash,
	}

	result, err := solana.SimulateSOLTransferUnsigned(ctx, rpcURL, plan)

	out := map[string]any{
		"rpc":        rpcURL,
		"plan":       plan,
		"blockhash":  blockhash,
		"logs":       result.Logs,
		"units":      result.Units,
		"successful": err == nil,
		"error":      nil,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	}
	if err != nil {
		out["error"] = err.Error()
	}

	if jsonOutput {
		b, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(b))
		return
	}

	fmt.Println("========================================")
	fmt.Println("MIOS SIMULATION")
	fmt.Println("========================================")
	fmt.Printf("RPC:        %s\n", rpcURL)
	fmt.Printf("From:       %s\n", from)
	fmt.Printf("To:         %s\n", to)
	fmt.Printf("Lamports:   %d\n", lamports)
	fmt.Printf("Blockhash:  %s\n", blockhash.Blockhash)
	fmt.Printf("Successful: %v\n", out["successful"])
	if err != nil {
		fmt.Printf("Error:      %s\n", err.Error())
	}
	if len(result.Logs) > 0 {
		fmt.Println("--- LOGS ---")
		for _, l := range result.Logs {
			fmt.Printf("  %s\n", l)
		}
	}
	fmt.Printf("Compute Units: %d\n", result.Units)
	fmt.Println("========================================")
}

func runVaultVerify(args []string) {
	address := ""
	rpcURL := ""
	jsonOutput := false
	for i := 0; i < len(args); i++ {
		switch {
		case strings.HasPrefix(args[i], "--address="):
			address = strings.TrimPrefix(args[i], "--address=")
		case strings.HasPrefix(args[i], "--rpc="):
			rpcURL = strings.TrimPrefix(args[i], "--rpc=")
		case args[i] == "--json":
			jsonOutput = true
		}
	}
	if address == "" {
		address = os.Getenv("MIOS_VAULT_ADDRESS")
	}
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_SOLANA_RPC")
	}
	if rpcURL == "" {
		rpcURL = os.Getenv("SOLANA_RPC_URL")
	}
	if address == "" {
		fmt.Fprintln(os.Stderr, "ERROR: vault address is required (--address=...)")
		os.Exit(1)
	}
	if rpcURL == "" {
		fmt.Fprintln(os.Stderr, "ERROR: RPC URL is required (--rpc=...)")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	gw := solana.New(rpcURL)
	account, err := gw.Account(ctx, address)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: vault verify: %v\n", err)
		os.Exit(1)
	}

	out := map[string]any{
		"address":     address,
		"rpc":         rpcURL,
		"exists":      account.Exists,
		"owner":       account.Owner,
		"lamports":    account.Lamports,
		"executable":  account.Executable,
		"data_length": len(account.Data),
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	}

	if jsonOutput {
		b, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: json marshal: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(b))
		return
	}

	fmt.Println("========================================")
	fmt.Println("MIOS VAULT VERIFY")
	fmt.Println("========================================")
	fmt.Printf("Address:    %s\n", address)
	fmt.Printf("RPC:        %s\n", rpcURL)
	fmt.Printf("Exists:     %v\n", account.Exists)
	fmt.Printf("Owner:      %s\n", account.Owner)
	fmt.Printf("Lamports:   %d\n", account.Lamports)
	fmt.Printf("Executable: %v\n", account.Executable)
	fmt.Printf("Data Len:   %d\n", len(account.Data))
	fmt.Printf("Timestamp:  %s\n", out["timestamp"])
	fmt.Println("========================================")
}

// runSettlement, `mios settlement <destination> <amount>` formunu
// `mios payment execute --to <destination> --lamports <amount> --broadcast` formuna cevirir.
// Gercek para gondermek icin varsayilan olarak broadcast eder; `--dry-run` ile sadece simule eder.
func runSettlement(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "ERROR: mios settlement <destination> <amount> [--dry-run]")
		os.Exit(1)
	}
	to := args[0]
	amount := args[1]

	var lamports uint64
	if strings.Contains(amount, ".") {
		sol, err := strconv.ParseFloat(amount, 64)
		if err != nil || sol <= 0 {
			fmt.Fprintf(os.Stderr, "ERROR: amount must be a positive SOL value: %v\n", err)
			os.Exit(1)
		}
		lamports = uint64(math.Round(sol * 1_000_000_000))
	} else {
		v, err := strconv.ParseUint(amount, 10, 64)
		if err != nil || v == 0 {
			fmt.Fprintf(os.Stderr, "ERROR: amount must be a positive integer (lamports): %v\n", err)
			os.Exit(1)
		}
		lamports = v
	}

	execArgs := []string{"--to", to, "--lamports", strconv.FormatUint(lamports, 10), "--broadcast"}
	for _, a := range args[2:] {
		if a == "--dry-run" {
			// broadcast flag'ini cikar; runPaymentExecute default dry-run yapar.
			execArgs = execArgs[:len(execArgs)-1]
			continue
		}
		execArgs = append(execArgs, a)
	}

	runPaymentExecute(execArgs)
}

type settlementReceipt struct {
	Signature          string `json:"signature"`
	Source             string `json:"source"`
	Destination        string `json:"destination"`
	AmountLamports     uint64 `json:"amount_lamports"`
	Slot               uint64 `json:"slot"`
	ConfirmationStatus string `json:"confirmation_status"`
	Finalized          bool   `json:"finalized"`
	EvidenceID         string `json:"evidence_id"`
	EvidencePath       string `json:"evidence_path"`
	CFELRecordHash     string `json:"cfel_record_hash"`
	CFELLocked         bool   `json:"cfel_locked"`
	CFELIndex          int    `json:"cfel_index"`
	CFELPreviousHash   string `json:"cfel_previous_hash"`
	CFELCurrentHash    string `json:"cfel_current_hash"`
	CFELLedgerPath     string `json:"cfel_ledger_path"`
	Timestamp          string `json:"timestamp"`
}

func buildSettlementReceipt(signature, source, destination string, amountLamports, slot uint64, finalized bool) settlementReceipt {
	evidence := verification.FromSolanaTransaction(signature, slot, finalized, true)
	record, _ := cfel.FromEvidence(evidence)

	r := settlementReceipt{
		Signature:          signature,
		Source:             source,
		Destination:        destination,
		AmountLamports:     amountLamports,
		Slot:               slot,
		ConfirmationStatus: "finalized",
		Finalized:          finalized,
		EvidenceID:         record.EvidenceID,
		CFELRecordHash:     record.RecordHash,
		CFELLocked:         record.Locked,
		Timestamp:          time.Now().UTC().Format(time.RFC3339),
	}

	entry, index, ledgerPath, err := cfel.Append(record)
	if err == nil {
		r.CFELIndex = index
		r.CFELPreviousHash = entry.PreviousHash
		r.CFELCurrentHash = entry.CurrentHash
		r.CFELLedgerPath = ledgerPath
	} else {
		fmt.Fprintf(os.Stderr, "WARNING: CFEL ledger append failed: %v\n", err)
	}

	if path, err := writeReceiptFile(r); err == nil {
		r.EvidencePath = path
	} else {
		fmt.Fprintf(os.Stderr, "WARNING: receipt could not be written: %v\n", err)
	}

	return r
}

func writeReceiptFile(r settlementReceipt) (string, error) {
	root := os.Getenv("MIOS_ROOT")
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		root = wd
	}
	dir := filepath.Join(root, "evidence")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	path := filepath.Join(dir, fmt.Sprintf("receipt-%s.json", r.Signature))
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(path, b, 0o644); err != nil {
		return "", err
	}

	return path, nil
}

func printSettlementReceipt(r settlementReceipt) {
	fmt.Println("\n--- SETTLEMENT RECEIPT ---")
	fmt.Printf("Signature:       %s\n", r.Signature)
	fmt.Printf("Source:          %s\n", r.Source)
	fmt.Printf("Destination:     %s\n", r.Destination)
	fmt.Printf("Amount:          %d lamports\n", r.AmountLamports)
	fmt.Printf("Slot:            %d\n", r.Slot)
	fmt.Printf("Confirmation:    %s\n", r.ConfirmationStatus)
	fmt.Printf("Finalized:       %v\n", r.Finalized)
	fmt.Printf("Evidence ID:     %s\n", r.EvidenceID)
	fmt.Printf("Evidence Path:   %s\n", r.EvidencePath)
	fmt.Printf("CFEL Record:     %s\n", r.CFELRecordHash)
	fmt.Printf("CFEL Locked:     %v\n", r.CFELLocked)
	fmt.Printf("CFEL Index:      %d\n", r.CFELIndex)
	fmt.Printf("CFEL Previous:   %s\n", r.CFELPreviousHash)
	fmt.Printf("CFEL Current:    %s\n", r.CFELCurrentHash)
	fmt.Printf("CFEL Ledger:     %s\n", r.CFELLedgerPath)
	fmt.Printf("Timestamp:       %s\n", r.Timestamp)
	fmt.Println("--- END RECEIPT ---")
}
