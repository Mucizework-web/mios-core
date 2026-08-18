package quote

import "context"

type Request struct {
	Network     string `json:"network"`
	InputMint   string `json:"input_mint"`
	OutputMint  string `json:"output_mint"`
	Amount      uint64 `json:"amount"`
	SlippageBps uint64 `json:"slippage_bps"`
}

type Result struct {
	Provider       string `json:"provider"`
	Status         string `json:"status"`
	InputMint      string `json:"input_mint"`
	OutputMint     string `json:"output_mint"`
	InputAmount    uint64 `json:"input_amount"`
	OutputAmount   uint64 `json:"output_amount"`
	PriceImpactPct string `json:"price_impact_pct,omitempty"`
	RouteAvailable bool   `json:"route_available"`
	ExecutionReady bool   `json:"execution_ready"`
}

type Provider interface {
	Quote(context.Context, Request) (Result, error)
}
