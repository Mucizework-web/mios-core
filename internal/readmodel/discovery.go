package readmodel

import (
	"context"
	"fmt"
	"sort"

	"github.com/mios-platform/mios/internal/blockchain/solana"
)

// DiscoveredTransaction, EAAC geçmişindeki tek bir transaction'ı
// sınıflandırır.
type DiscoveredTransaction struct {
	Signature          string `json:"signature"`
	Slot               uint64 `json:"slot"`
	BlockTime          int64  `json:"block_time"`
	ConfirmationStatus string `json:"confirmation_status"`
	Source             string `json:"source"`
	Destination        string `json:"destination"`
	Lamports           uint64 `json:"lamports"`
	Fee                uint64 `json:"fee"`
	MetaErr            string `json:"meta_err"`
	Classification     string `json:"classification"`
	Finalized          bool   `json:"finalized"`
}

// Discover, verilen treasury adresinin Devnet geçmişini tarar ve
// gerçek transferleri sınıflandırır. Mock/static data üretmez.
func Discover(
	ctx context.Context,
	gateway *solana.Gateway,
	treasury string,
	limit int,
) ([]DiscoveredTransaction, error) {
	if treasury == "" {
		return nil, fmt.Errorf("treasury address is required")
	}

	signatures, err := gateway.SignaturesForAddress(ctx, treasury, limit)
	if err != nil {
		return nil, fmt.Errorf("getSignaturesForAddress: %w", err)
	}

	var out []DiscoveredTransaction
	for _, info := range signatures {
		inspection, err := gateway.Transaction(ctx, info.Signature)
		if err != nil {
			out = append(out, DiscoveredTransaction{
				Signature:      info.Signature,
				Slot:           info.Slot,
				BlockTime:      info.BlockTime,
				MetaErr:        "rpc_error",
				Classification: "UNKNOWN",
				Finalized:      false,
			})
			continue
		}

		metaErr := "null"
		if !inspection.Success {
			metaErr = "meta.err != nil"
		}

		dt := DiscoveredTransaction{
			Signature:          info.Signature,
			Slot:               inspection.Slot,
			BlockTime:          info.BlockTime,
			ConfirmationStatus: info.ConfirmationStatus,
			Fee:                inspection.Fee,
			Lamports:           inspection.Lamports,
			Finalized:          inspection.Finalized,
			MetaErr:            metaErr,
		}

		// Source/destination extraction from SystemProgram transfer.
		dt.Source, dt.Destination = sourceDestination(inspection)

		dt.Classification = classifyTransaction(treasury, dt)

		out = append(out, dt)
	}

	// En yeni transaction en üstte.
	sort.Slice(out, func(i, j int) bool {
		return out[i].Slot > out[j].Slot
	})

	return out, nil
}

func sourceDestination(inspection solana.TransactionInspection) (string, string) {
	const systemProgramID = "11111111111111111111111111111111"
	for _, inst := range inspection.Instructions {
		if inst.ProgramID != systemProgramID {
			continue
		}
		if len(inst.AccountIndex) < 2 {
			continue
		}
		src := safeAccount(inspection.Accounts, inst.AccountIndex[0])
		dst := safeAccount(inspection.Accounts, inst.AccountIndex[1])
		return src, dst
	}
	return safeAccount(inspection.Accounts, 0), ""
}

func safeAccount(accounts []string, index int) string {
	if index >= 0 && index < len(accounts) {
		return accounts[index]
	}
	return ""
}

func classifyTransaction(treasury string, dt DiscoveredTransaction) string {
	if dt.Source == "" && dt.Destination == "" && dt.Lamports == 0 {
		if dt.Fee > 0 {
			return "FEE_ONLY"
		}
		return "UNKNOWN"
	}

	if dt.Source == treasury && dt.Destination == treasury {
		return "SELF_TRANSFER"
	}

	if dt.Source == treasury && dt.Destination != "" {
		if dt.Lamports == 1 {
			return "DEVNET_TEST_SETTLEMENT"
		}
		return "OUTGOING_TRANSFER"
	}

	if dt.Destination == treasury {
		return "INCOMING_FUNDING"
	}

	return "UNKNOWN"
}
