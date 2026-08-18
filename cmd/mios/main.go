package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mios-platform/mios/internal/audit"
	"github.com/mios-platform/mios/internal/blockchain/idl"
	"github.com/mios-platform/mios/internal/blockchain/solana"
	"github.com/mios-platform/mios/internal/economics"
	"github.com/mios-platform/mios/internal/economics/mqi"
	epanel "github.com/mios-platform/mios/internal/economics/panel"
	"github.com/mios-platform/mios/internal/governance"
	mpanel "github.com/mios-platform/mios/internal/panel"
	"github.com/mios-platform/mios/internal/pipeline"
	"github.com/mios-platform/mios/internal/readmodel"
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
		case "payment":
			if len(os.Args) >= 3 && os.Args[2] == "execute" {
				runPaymentExecute(os.Args[3:])
				return
			}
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
			Snapshot              epanel.Snapshot        `json:"snapshot"`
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
			"pda":                 programConfigPda.String(),
			"multisig_creation_fee": fee,
			"treasury":            treasury.String(),
			"owner":               pcInfo.Owner,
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
