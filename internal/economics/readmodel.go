package economics

import (
	"context"
	"fmt"

	"github.com/mios-platform/mios/internal/blockchain/solana"
	"github.com/mios-platform/mios/internal/economics/mqi"
	"github.com/mios-platform/mios/internal/economics/panel"
	"github.com/mios-platform/mios/internal/pipeline"
	"github.com/mios-platform/mios/internal/treasury"
	"github.com/mios-platform/mios/internal/treasury/settlement"
	"github.com/mios-platform/mios/internal/verification"
)

// Validate enforces the economic invariants for an observation.
func (o Observation) Validate() error {
	if o.Network == "" {
		return fmt.Errorf("network is required")
	}

	if o.Asset == "" {
		return fmt.Errorf("asset is required")
	}

	if o.Verified && !o.Finalized {
		return fmt.Errorf("verified requires finalized")
	}

	if o.CFELLocked && !o.Verified {
		return fmt.Errorf("CFEL locked requires verified")
	}

	if o.FeeRevenue > o.GrossAmount {
		return fmt.Errorf("fee revenue %d exceeds gross amount %d", o.FeeRevenue, o.GrossAmount)
	}

	wantNet := int64(o.FeeRevenue) - int64(o.NetworkCost)
	if o.NetRevenue != wantNet {
		return fmt.Errorf("net revenue %d != %d", o.NetRevenue, wantNet)
	}

	return nil
}

// Observation is the economic readmodel for a single verified settlement.
type Observation struct {
	Network               string `json:"network"`
	Asset                 string `json:"asset"`
	GrossAmount           uint64 `json:"gross_amount"`
	FeeRevenue            uint64 `json:"fee_revenue"`
	NetworkCost           uint64 `json:"network_cost"`
	NetRevenue            int64  `json:"net_revenue"`
	SettlementSucceeded   bool   `json:"settlement_succeeded"`
	Finalized             bool   `json:"finalized"`
	Verified              bool   `json:"verified"`
	CFELLocked            bool   `json:"cfel_locked"`
	FeeRecipient          string `json:"fee_recipient,omitempty"`
	Source                string `json:"source,omitempty"`
	Destination           string `json:"destination,omitempty"`
	TreasuryID            string `json:"treasury_id,omitempty"`
	TreasuryBalance       uint64 `json:"treasury_balance"`
	TreasuryBalanceStatus string `json:"treasury_balance_status"`
	SettlementID          string `json:"settlement_id,omitempty"`
	Signature             string `json:"signature"`
	Slot                  uint64 `json:"slot"`
	CFELRecordID          string `json:"cfel_record_id,omitempty"`
}

// Summary builds a single-observation panel.Summary from an observation.
func Summary(obs Observation) panel.Summary {
	count := uint64(0)
	if obs.SettlementSucceeded {
		count = 1
	}

	return panel.Summary{
		SettlementCount: count,
		SuccessfulCount: count,
		FinalizedCount:  boolToCount(obs.Finalized),
		VerifiedCount:   boolToCount(obs.Verified),
		CFELLockedCount: boolToCount(obs.CFELLocked),
		GrossVolume:     obs.GrossAmount,
		FeeRevenue:      obs.FeeRevenue,
		NetworkCost:     obs.NetworkCost,
		NetRevenue:      obs.NetRevenue,
	}
}

func boolToCount(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}

// ObserveTransaction verifies a real Solana transaction and derives the
// economic observation, panel summary and MQI score.
func ObserveTransaction(
	ctx context.Context,
	gateway *solana.Gateway,
	signature string,
	treasuryAddress string,
) (Observation, panel.Snapshot, mqi.Score, error) {
	if signature == "" {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("transaction signature is required")
	}

	inspection, err := gateway.Transaction(ctx, signature)
	if err != nil {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("transaction inspection: %w", err)
	}

	if !inspection.Finalized {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("transaction is not finalized")
	}

	if !inspection.Success {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("transaction meta.err is not nil")
	}

	result, err := pipeline.VerifySolanaTransaction(inspection)
	if err != nil {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("verification pipeline: %w", err)
	}

	evidence := result.Evidence
	record := result.CFEL

	if evidence.State != verification.Verified {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("evidence is not VERIFIED: %s", evidence.State)
	}

	if err := record.Validate(); err != nil {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("cfel record: %w", err)
	}

	source, destination := sourceDestinationFromTransfer(inspection)

	s := &settlement.Settlement{
		ID:           fmt.Sprintf("SET-%d", inspection.Slot),
		Network:      "solana-devnet",
		Asset:        "SOL",
		Source:       source,
		Destination:  destination,
		FeeRecipient: safeAccount(inspection.Accounts, 0),
		GrossAmount:  inspection.Lamports,
		FeeAmount:    0,
		NetAmount:    inspection.Lamports,
		Signature:    signature,
		Slot:         inspection.Slot,
		Status:       settlement.StatusSubmitted,
	}

	if s.Slot == 0 {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("settlement finalized slot is required")
	}

	if err := s.MarkFinalized(s.Slot); err != nil {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("settlement finalize: %w", err)
	}

	if err := settlement.BindVerification(s, evidence, record); err != nil {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("settlement binding: %w", err)
	}

	treasuryID := treasuryAddress
	treasuryBalance, treasuryBalanceStatus := uint64(0), "TREASURY_UNCONFIRMED"
	if treasuryAddress != "" {
		account, err := gateway.Account(ctx, treasuryAddress)
		if err == nil && account.Exists {
			treasuryBalance = account.Lamports
		}
		if treasury.IsConfirmedDevnetTreasury(treasuryAddress) {
			treasuryBalanceStatus = "TREASURY_CONFIRMED"
		}
	}

	obs := Observation{
		Network:               s.Network,
		Asset:                 s.Asset,
		GrossAmount:           s.GrossAmount,
		FeeRevenue:            s.FeeAmount,
		NetworkCost:           inspection.Fee,
		NetRevenue:            int64(s.FeeAmount) - int64(inspection.Fee),
		SettlementSucceeded:   s.Status == settlement.StatusVerified,
		Finalized:             true,
		Verified:              true,
		CFELLocked:            record.Locked,
		FeeRecipient:          s.FeeRecipient,
		Source:                s.Source,
		Destination:           s.Destination,
		TreasuryID:            treasuryID,
		TreasuryBalance:       treasuryBalance,
		TreasuryBalanceStatus: treasuryBalanceStatus,
		SettlementID:          s.ID,
		Signature:             s.Signature,
		Slot:                  s.Slot,
		CFELRecordID:          s.CFELRecordID,
	}

	summary := Summary(obs)

	mqiIn := mqi.Input{
		ExecutionSuccess: obs.SettlementSucceeded,
		Finalized:        obs.Finalized,
		Verified:         obs.Verified,
		EvidenceLocked:   obs.CFELLocked,
		Settlement:       obs.SettlementSucceeded,
		SecurityClean:    true,
		Auditable:        obs.CFELLocked,
		Reliable:         obs.Finalized,
	}

	score, err := mqi.Calculate(mqiIn)
	if err != nil {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("mqi calculation: %w", err)
	}

	snapshot, err := panel.Build(panel.Inputs{
		MQI:                   score.Total,
		RiskScore:             0,
		TreasuryBalance:       obs.TreasuryBalance,
		TreasuryBalanceStatus: obs.TreasuryBalanceStatus,
		Summary:               summary,
	})
	if err != nil {
		return Observation{}, panel.Snapshot{}, mqi.Score{}, fmt.Errorf("panel build: %w", err)
	}

	return obs, snapshot, score, nil
}

func safeAccount(accounts []string, index int) string {
	if index >= 0 && index < len(accounts) {
		return accounts[index]
	}
	return ""
}

func sourceDestinationFromTransfer(inspection solana.TransactionInspection) (string, string) {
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
	return safeAccount(inspection.Accounts, 0), safeAccount(inspection.Accounts, 1)
}
