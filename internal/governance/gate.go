package governance

import (
	"fmt"
	"os"
	"strings"
)

// TransferInput, bir Solana transferinin güvenlik kapılarına sokulan
// girdisidir.
type TransferInput struct {
	Network    string
	From       string
	To         string
	FeePayer   string
	Lamports   uint64
	Signer     string
	Treasury   string
	Balance    uint64
	Simulation bool
	Evidence   bool
}

// Validate, transfer öncesi zorunlu güvenlik kapılarını sıralar.
// Bir gate başarısız olursa işlem durur; risk skoru bu gate'leri
// geçemez.
func Validate(in TransferInput) error {
	if in.Network == "" {
		return fmt.Errorf("missing network")
	}

	if strings.Contains(in.Network, "mainnet") && os.Getenv("MIOS_ALLOW_MAINNET") != "1" {
		return fmt.Errorf("mainnet is locked; set MIOS_ALLOW_MAINNET=1 to override")
	}

	if in.From == "" {
		return fmt.Errorf("missing fee payer")
	}

	if in.To == "" {
		return fmt.Errorf("invalid destination: empty")
	}

	if in.To == in.From {
		return fmt.Errorf("invalid destination: same as source")
	}

	if in.FeePayer == "" {
		return fmt.Errorf("missing fee payer")
	}

	if in.FeePayer != in.From {
		return fmt.Errorf("unauthorized signer: fee payer mismatch")
	}

	if in.Signer == "" {
		return fmt.Errorf("unauthorized signer: empty")
	}

	if in.Signer != in.From {
		return fmt.Errorf("unauthorized signer: signer does not match source")
	}

	if in.Treasury != "" && in.Treasury != in.From {
		return fmt.Errorf("wrong treasury: source is not the configured treasury")
	}

	if in.Lamports == 0 {
		return fmt.Errorf("invalid transaction message: zero lamports")
	}

	if in.Balance < in.Lamports+5000 {
		return fmt.Errorf("insufficient balance: have=%d need=%d", in.Balance, in.Lamports+5000)
	}

	if !in.Simulation {
		return fmt.Errorf("simulation not executed")
	}

	if !in.Evidence {
		return fmt.Errorf("invalid evidence: missing")
	}

	return nil
}
