package panel

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveTreasury(t *testing.T) {
	dir := t.TempDir()

	registry := `{
"version": "1.0.0",
"chain": "ethereum",
"network": "ethereum-mainnet",
"wallets": [{
"id": "13_HAZINE_MERKEZ_BANKASI",
"name": "13_HAZINE_MERKEZ_BANKASI",
"address": "0x2f3560df5eb99e4a89a0cd0e4576d061f4a2cbc2",
"role": "TREASURY_BANK",
"status": "ENABLED",
"balance_try": 0
}]
}`

	path := filepath.Join(dir, "real-wallets.json")
	if err := os.WriteFile(path, []byte(registry), 0600); err != nil {
		t.Fatal(err)
	}

	info, err := ResolveTreasury(path, "ethereum-mainnet")
	if err != nil {
		t.Fatal(err)
	}

	if info.ID != "13_HAZINE_MERKEZ_BANKASI" {
		t.Fatalf("unexpected treasury ID: %s", info.ID)
	}

	if info.Address != "0x2f3560df5eb99e4a89a0cd0e4576d061f4a2cbc2" {
		t.Fatalf("unexpected treasury address: %s", info.Address)
	}
}
