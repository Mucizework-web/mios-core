package rpc

import (
	"fmt"
	"os"
)

type Provider interface {
	URL() string
	IsPrivate() bool
	Label() string
}

type PublicProvider struct{ url string }

func (p PublicProvider) URL() string       { return p.url }
func (p PublicProvider) IsPrivate() bool   { return false }
func (p PublicProvider) Label() string     { return "PUBLIC" }

type PrivateProvider struct{ url string }

func (p PrivateProvider) URL() string      { return p.url }
func (p PrivateProvider) IsPrivate() bool  { return true }
func (p PrivateProvider) Label() string    { return "PRIVATE" }

type NotConfigured struct{}

func (p NotConfigured) URL() string        { return "" }
func (p NotConfigured) IsPrivate() bool    { return false }
func (p NotConfigured) Label() string      { return "NOT_CONFIGURED" }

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
