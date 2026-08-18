package rpc

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mios-platform/mios/internal/blockchain/solana"
)

// Provider, Solana RPC saglayici abstraction'idir.
// Production kullanimi icin Health check, timeout ve error handling saglar.
type Provider interface {
	URL() string
	IsPrivate() bool
	Label() string
	// Health, RPC'nin canli oldugunu getHealth cagrisi ile dogrular.
	// Context timeout'u cagrıyı zorunlu kilar.
	Health(ctx context.Context) error
}

type PublicProvider struct{ url string }

func (p PublicProvider) URL() string     { return p.url }
func (p PublicProvider) IsPrivate() bool { return false }
func (p PublicProvider) Label() string   { return "PUBLIC" }

func (p PublicProvider) Health(ctx context.Context) error {
	return healthCheck(ctx, p.url)
}

type PrivateProvider struct{ url string }

func (p PrivateProvider) URL() string     { return p.url }
func (p PrivateProvider) IsPrivate() bool { return true }
func (p PrivateProvider) Label() string   { return "PRIVATE" }

func (p PrivateProvider) Health(ctx context.Context) error {
	return healthCheck(ctx, p.url)
}

type NotConfigured struct{}

func (p NotConfigured) URL() string      { return "" }
func (p NotConfigured) IsPrivate() bool  { return false }
func (p NotConfigured) Label() string    { return "NOT_CONFIGURED" }
func (p NotConfigured) Health(ctx context.Context) error {
	return fmt.Errorf("rpc not configured")
}

func healthCheck(ctx context.Context, url string) error {
	if url == "" {
		return fmt.Errorf("rpc url is empty")
	}
	gw := solana.New(url)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err := gw.Health(ctx)
	return err
}

func Load(name string) Provider {
	private := os.Getenv("SOLANA_PRIVATE_RPC_URL")
	if private != "" {
		return PrivateProvider{url: private}
	}
	public := os.Getenv("SOLANA_RPC_URL")
	if public != "" {
		return PublicProvider{url: public}
	}
	return NotConfigured{}
}

func MustLoad(name string) (Provider, error) {
	p := Load(name)
	if _, ok := p.(NotConfigured); ok {
		return nil, fmt.Errorf("no RPC configured")
	}
	return p, nil
}
