package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	mpanel "github.com/mios-platform/mios/internal/panel"
	"github.com/mios-platform/mios/internal/trading"
	"github.com/mios-platform/mios/internal/trading/quote"
	"github.com/mios-platform/mios/internal/wallet"
)

func main() {
	port := os.Getenv("MIOS_HTTP_PORT")
	if port == "" {
		port = "8080"
	}

	tradingNetwork := os.Getenv("MIOS_TRADING_NETWORK")
	if tradingNetwork == "" {
		tradingNetwork = "solana-devnet"
	}

	tradingMarket := os.Getenv("MIOS_TRADING_MARKET")
	if tradingMarket == "" {
		tradingMarket = "SOL/USDC"
	}

	tradingStrategy := os.Getenv("MIOS_TRADING_STRATEGY")
	if tradingStrategy == "" {
		tradingStrategy = "MANUAL"
	}

	tradingEngine := trading.NewEngine(
		tradingNetwork,
		tradingMarket,
		tradingStrategy,
	)

	jsonResponse := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(value)
	}

	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, map[string]string{
			"status": "ok",
			"source": "MIOS_PANEL_SERVER",
		})
	})

	http.HandleFunc("/api/panels", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, mpanel.Registry())
	})

	http.HandleFunc("/api/panels/not-verified", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, mpanel.NotVerifiedPanels())
	})

	http.HandleFunc("/api/wallets", func(w http.ResponseWriter, r *http.Request) {
		regs, err := wallet.LoadAll()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			jsonResponse(w, map[string]string{"error": err.Error()})
			return
		}
		jsonResponse(w, regs)
	})

	http.HandleFunc("/api/trading/status", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, tradingEngine.Status())
	})

	http.HandleFunc("/api/trading/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		tradingEngine.Start()
		jsonResponse(w, tradingEngine.Status())
	})

	http.HandleFunc("/api/trading/quote", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		amount := uint64(1_000_000)

		req := quote.Request{
			Network:     tradingNetwork,
			InputMint:   r.URL.Query().Get("input_mint"),
			OutputMint:  r.URL.Query().Get("output_mint"),
			Amount:      amount,
			SlippageBps: 50,
		}

		if req.InputMint == "" {
			req.InputMint = "SOL"
		}
		if req.OutputMint == "" {
			req.OutputMint = "USDC"
		}

		result, err := tradingEngine.Quote(context.Background(), req)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			jsonResponse(w, map[string]any{
				"status": "QUOTE_FAILED",
				"error":  err.Error(),
			})
			return
		}

		jsonResponse(w, result)
	})
	http.HandleFunc("/api/trading/stop", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		tradingEngine.Stop()
		jsonResponse(w, tradingEngine.Status())
	})

	http.HandleFunc("/api/trading/block", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		reason := r.URL.Query().Get("reason")
		if reason == "" {
			reason = "MANUAL_BLOCK"
		}

		tradingEngine.Block(reason)
		jsonResponse(w, tradingEngine.Status())
	})

	registerTaskRoutes()

	http.Handle("/", http.FileServer(http.Dir("web")))

	log.Printf("MIOS panel server baÃ…Å¸latÃ„Â±ldÃ„Â±: http://localhost:%s", port)

	if err := http.ListenAndServe("0.0.0.0:"+port, nil); err != nil {
		log.Fatalf("server: %v", err)
	}
}




