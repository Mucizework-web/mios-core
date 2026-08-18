package treasury

import "testing"

func TestFindWalletByNetworkAndRole(t *testing.T) {
	registry := Registry{
		Network: "ethereum-mainnet",
		Wallets: []Wallet{
			{
				ID:      "13_HAZINE_MERKEZ_BANKASI",
				Name:    "13_HAZINE_MERKEZ_BANKASI",
				Address: "0x2f3560df5eb99e4a89a0cd0e4576d061f4a2cbc2",
				Role:    "TREASURY_BANK",
				Status:  "ACTIVE",
				Network: "ethereum-mainnet",
			},
		},
	}

	wallet, err := registry.FindWallet(
		"ethereum-mainnet",
		"TREASURY_BANK",
	)
	if err != nil {
		t.Fatal(err)
	}

	if wallet.Address != "0x2f3560df5eb99e4a89a0cd0e4576d061f4a2cbc2" {
		t.Fatalf("unexpected treasury address: %s", wallet.Address)
	}
}

func TestFindWalletRejectsWrongNetwork(t *testing.T) {
	registry := Registry{
		Network: "ethereum-mainnet",
		Wallets: []Wallet{
			{
				Address: "0x2f3560df5eb99e4a89a0cd0e4576d061f4a2cbc2",
				Role:    "TREASURY_BANK",
				Status:  "ACTIVE",
				Network: "ethereum-mainnet",
			},
		},
	}

	if _, err := registry.FindWallet(
		"solana-mainnet",
		"TREASURY_BANK",
	); err == nil {
		t.Fatal("expected wrong-network wallet to be rejected")
	}
}
