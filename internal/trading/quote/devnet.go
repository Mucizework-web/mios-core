package quote

import (
	"context"
	"fmt"
)

type DevnetProvider struct{}

func (DevnetProvider) Quote(ctx context.Context, req Request) (Result, error) {
	if req.Network != "solana-devnet" {
		return Result{}, fmt.Errorf("devnet provider requires solana-devnet")
	}

	return Result{
		Provider:       "DEVNET_NO_LIQUIDITY_PROVIDER",
		Status:         "UNAVAILABLE",
		InputMint:      req.InputMint,
		OutputMint:     req.OutputMint,
		InputAmount:    req.Amount,
		RouteAvailable: false,
		ExecutionReady: false,
	}, nil
}
