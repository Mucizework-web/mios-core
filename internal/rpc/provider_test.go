package rpc

import (
	"os"
	"testing"
)

func TestLoadPrivate(t *testing.T) {
	os.Setenv("SOLANA_PRIVATE_RPC_URL", "https://private.example.com")
	os.Unsetenv("SOLANA_RPC_URL")
	p := Load("solana")
	if !p.IsPrivate() {
		t.Fatalf("expected private")
	}
	if p.URL() != "https://private.example.com" {
		t.Fatalf("unexpected url: %s", p.URL())
	}
}

func TestLoadPublic(t *testing.T) {
	os.Unsetenv("SOLANA_PRIVATE_RPC_URL")
	os.Setenv("SOLANA_RPC_URL", "https://api.devnet.solana.com")
	p := Load("solana")
	if p.IsPrivate() {
		t.Fatalf("expected public")
	}
	if p.URL() != "https://api.devnet.solana.com" {
		t.Fatalf("unexpected url: %s", p.URL())
	}
}

func TestLoadNotConfigured(t *testing.T) {
	os.Unsetenv("SOLANA_PRIVATE_RPC_URL")
	os.Unsetenv("SOLANA_RPC_URL")
	p := Load("solana")
	if p.Label() != "NOT_CONFIGURED" {
		t.Fatalf("expected NOT_CONFIGURED, got %s", p.Label())
	}
}
