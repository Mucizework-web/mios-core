package trading

import (
	"context"
	"fmt"
	"sync"

	"github.com/mios-platform/mios/internal/trading/quote"
)

type BotState string

const (
	BotStopped BotState = "STOPPED"
	BotRunning BotState = "RUNNING"
	BotBlocked BotState = "BLOCKED"
)

type Status struct {
	State       BotState `json:"state"`
	Network     string   `json:"network"`
	Mode        string   `json:"mode"`
	Market      string   `json:"market"`
	Strategy    string   `json:"strategy"`
	RiskStatus  string   `json:"risk_status"`
	QuoteStatus string   `json:"quote_status"`
	Provider    string   `json:"provider"`
	LastSignal  string   `json:"last_signal,omitempty"`
	LastOrder   string   `json:"last_order,omitempty"`
}

type Engine struct {
	mu       sync.RWMutex
	status   Status
	provider quote.Provider
}

func NewEngine(network, market, strategy string) *Engine {
	return &Engine{
		status: Status{
			State:       BotStopped,
			Network:     network,
			Mode:        "DEVNET",
			Market:      market,
			Strategy:    strategy,
			RiskStatus:  "NOT_EVALUATED",
			QuoteStatus: "NOT_REQUESTED",
			Provider:    "DEVNET_NO_LIQUIDITY_PROVIDER",
		},
	}
}

func (e *Engine) Status() Status {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.status
}

func (e *Engine) Start() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.status.State = BotRunning
	e.status.RiskStatus = "PENDING"
}

func (e *Engine) Quote(ctx context.Context, req quote.Request) (quote.Result, error) {
	e.mu.RLock()
	provider := e.provider
	e.mu.RUnlock()

	if provider == nil {
		e.mu.Lock()
		e.status.QuoteStatus = "ERROR"
		e.status.RiskStatus = "BLOCKED_NO_PROVIDER"
		e.mu.Unlock()

		return quote.Result{}, fmt.Errorf("quote provider is not configured")
	}

	result, err := provider.Quote(ctx, req)
	if err != nil {
		e.mu.Lock()
		e.status.QuoteStatus = "ERROR"
		e.status.RiskStatus = "QUOTE_FAILED"
		e.mu.Unlock()
		return quote.Result{}, err
	}

	e.mu.Lock()
	e.status.QuoteStatus = result.Status
	e.status.Provider = result.Provider

	if !result.RouteAvailable || !result.ExecutionReady {
		e.status.RiskStatus = "QUOTE_BLOCKED"
	}

	e.mu.Unlock()

	return result, nil
}

func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.status.State = BotStopped
}

func (e *Engine) Block(reason string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.status.State = BotBlocked
	e.status.RiskStatus = reason
}
