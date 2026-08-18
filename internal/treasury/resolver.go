package treasury

import "fmt"

func (r Registry) FindWallet(network, role string) (Wallet, error) {
	if network == "" {
		return Wallet{}, fmt.Errorf("network is required")
	}
	if role == "" {
		return Wallet{}, fmt.Errorf("wallet role is required")
	}

	for _, wallet := range r.Wallets {
		if wallet.Role != role {
			continue
		}

		walletNetwork := wallet.Network
		if walletNetwork == "" {
			walletNetwork = r.Network
		}

		if walletNetwork != network {
			continue
		}

		if wallet.Address == "" {
			return Wallet{}, fmt.Errorf(
				"wallet %s has empty address",
				wallet.ID,
			)
		}

		if wallet.Status != "" && wallet.Status != "ACTIVE" && wallet.Status != "ENABLED" {
			return Wallet{}, fmt.Errorf(
				"wallet %s is not active",
				wallet.ID,
			)
		}

		return wallet, nil
	}

	return Wallet{}, fmt.Errorf(
		"no active wallet found for network=%s role=%s",
		network,
		role,
	)
}
