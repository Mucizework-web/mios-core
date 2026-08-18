package treasury

import (
	"encoding/json"
	"os"
)

type Wallet struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Address     string   `json:"address"`
	Network     string   `json:"network"`
	Role        string   `json:"role"`
	Status      string   `json:"status"`
	BalanceTRY  float64  `json:"balance_try"`
	Permissions []string `json:"permissions"`
}

type Registry struct {
	Version string   `json:"version"`
	Chain   string   `json:"chain"`
	Network string   `json:"network"`
	Wallets []Wallet `json:"wallets"`
}

func Load(path string) (Registry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Registry{}, err
	}

	var registry Registry
	if err := json.Unmarshal(raw, &registry); err != nil {
		return Registry{}, err
	}

	return registry, nil
}
