package wallet

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Registry struct {
	Version       string   `json:"version"`
	Chain         string   `json:"chain"`
	Network       string   `json:"network"`
	Generated     string   `json:"generated_at"`
	Wallets       []Wallet `json:"wallets"`
	Summary       Summary  `json:"summary"`
}

type Wallet struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	Address            string   `json:"address"`
	Role               string   `json:"role"`
	Status             string   `json:"status"`
	Balance            *Balance `json:"balance,omitempty"`
	Source             string   `json:"source"`
	Verified           bool     `json:"verified"`
	VerificationStatus string   `json:"verification_status"`
	Permissions        []string `json:"permissions"`
}

type Balance struct {
	Lamports uint64 `json:"lamports"`
	SOL      string `json:"sol"`
}

type Summary struct {
	TotalWallets  int `json:"total_wallets"`
	ActiveWallets int `json:"active_wallets"`
}

func LoadFromFile(path string) (Registry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Registry{}, err
	}
	var reg Registry
	if err := json.Unmarshal(data, &reg); err != nil {
		return Registry{}, err
	}
	return reg, nil
}

// mainnetAllowed, MIOS_ALLOW_MAINNET=1 ise true döner.
func mainnetAllowed() bool {
	return os.Getenv("MIOS_ALLOW_MAINNET") == "1"
}

// verifyStatus, wallet'ın chain/network ve MIOS_ALLOW_MAINNET ayarına göre durumunu döndürür.
func verifyStatus(chain, network string) string {
	if chain == "solana" && network == "solana-devnet" {
		return "INTERNAL_LEDGER (RPC PENDING)"
	}
	if chain == "ethereum" && network == "mainnet" {
		if mainnetAllowed() {
			return "MAINNET_ALLOWED (RPC PENDING)"
		}
		return "MAINNET_BLOCKED"
	}
	return "UNKNOWN"
}

func LoadAll() (map[string]Registry, error) {
	out := map[string]Registry{}
	root := os.Getenv("MIOS_ROOT")
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		root = cwd
	}

	paths := []struct {
		key  string
		path string
	}{
		{"solana-devnet", filepath.Join(root, "internal", "treasury", "solana-devnet-wallet.json")},
		{"internal-ledger", filepath.Join(root, "internal", "treasury", "real-wallets.json")},
	}

	for _, p := range paths {
		reg, err := LoadFromFile(p.path)
		if err != nil {
			continue
		}
		for i := range reg.Wallets {
			reg.Wallets[i].Source = "INTERNAL_LEDGER"
			reg.Wallets[i].VerificationStatus = verifyStatus(reg.Chain, reg.Network)
			// Verified flag yalnızca RPC ile doğrulandığında true olmalı.
			reg.Wallets[i].Verified = false
		}
		// Ethereum mainnet kaydı MIOS_ALLOW_MAINNET=0 iken aktif etiketlenmemeli.
		if reg.Chain == "ethereum" && reg.Network == "mainnet" && !mainnetAllowed() {
			for i := range reg.Wallets {
				if reg.Wallets[i].Status == "ENABLED" {
					reg.Wallets[i].Status = "BLOCKED"
				}
			}
		}
		out[p.key] = reg
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("wallet registry bulunamadı")
	}
	return out, nil
}
