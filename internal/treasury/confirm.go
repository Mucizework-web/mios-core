package treasury

import (
	"os"
	"path/filepath"
)

// defaultDevnetRegistry, gömülü olmayan dosya yolu; çalışma dizinine göre bulunur.
const defaultDevnetRegistry = "internal" + string(os.PathSeparator) + "treasury" + string(os.PathSeparator) + "solana-devnet-wallet.json"

// IsConfirmedDevnetTreasury, verilen adresin MIOS Solana Devnet treasury
// kaydındaki rolle eşleşip eşleşmediğini kontrol eder.
// Dosya yoksa veya rol uyuşmazsa false döner; yalnızca açık kanıt
// varsa true döner.
func IsConfirmedDevnetTreasury(address string) bool {
	if address == "" {
		return false
	}

	path := os.Getenv("MIOS_TREASURY_REGISTRY")
	if path == "" {
		// repo kökünden çalıştırma varsayımı
		path = defaultDevnetRegistry
	}

	// Göreli yolu mevcut çalışma dizinine göre çözümle.
	if !filepath.IsAbs(path) {
		cwd, err := os.Getwd()
		if err == nil {
			path = filepath.Join(cwd, path)
		}
	}

	reg, err := Load(path)
	if err != nil {
		return false
	}

	wallet, err := reg.FindWallet("solana-devnet", "MIOS_DEVNET_TREASURY")
	if err != nil {
		return false
	}

	return wallet.Address == address && (wallet.Status == "ENABLED" || wallet.Status == "ACTIVE" || wallet.Status == "")
}
