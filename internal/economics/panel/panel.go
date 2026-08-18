package panel

import (
	"fmt"
)

type Snapshot struct {
	MQI                   uint64 `json:"mqi"`
	RiskScore             uint64 `json:"risk_score"`
	ExecutionSuccess      uint64 `json:"execution_success_rate"`
	FinalizationRate      uint64 `json:"finalization_rate"`
	VerificationRate      uint64 `json:"verification_rate"`
	EvidenceIntegrity     uint64 `json:"evidence_integrity"`
	SettlementSuccess     uint64 `json:"settlement_success_rate"`
	SuccessfulCount       uint64 `json:"successful_count"`
	FinalizedCount        uint64 `json:"finalized_count"`
	VerifiedCount         uint64 `json:"verified_count"`
	CFELLockedCount       uint64 `json:"cfel_locked_records"`
	GrossVolume           uint64 `json:"gross_settlement_volume"`
	FeeRevenue            uint64 `json:"mios_fee_revenue"`
	NetworkCost           uint64 `json:"network_cost"`
	NetRevenue            int64  `json:"net_mios_revenue"`
	TreasuryBalance       uint64 `json:"treasury_balance"`
	TreasuryBalanceStatus string `json:"treasury_balance_status"`
}

type Summary struct {
	SettlementCount uint64
	SuccessfulCount uint64
	FinalizedCount  uint64
	VerifiedCount   uint64
	CFELLockedCount uint64
	GrossVolume     uint64
	FeeRevenue      uint64
	NetworkCost     uint64
	NetRevenue      int64
}
type Inputs struct {
	MQI                   uint64
	RiskScore             uint64
	TreasuryBalance       uint64
	TreasuryBalanceStatus string
	Summary               Summary
}

func Build(in Inputs) (Snapshot, error) {
	if in.MQI > 100 {
		return Snapshot{}, fmt.Errorf("MQI must be between 0 and 100")
	}

	if in.RiskScore > 100 {
		return Snapshot{}, fmt.Errorf("risk score must be between 0 and 100")
	}

	s := Snapshot{
		MQI:                   in.MQI,
		RiskScore:             in.RiskScore,
		SuccessfulCount:       in.Summary.SuccessfulCount,
		FinalizedCount:        in.Summary.FinalizedCount,
		VerifiedCount:         in.Summary.VerifiedCount,
		CFELLockedCount:       in.Summary.CFELLockedCount,
		GrossVolume:           in.Summary.GrossVolume,
		FeeRevenue:            in.Summary.FeeRevenue,
		NetworkCost:           in.Summary.NetworkCost,
		NetRevenue:            in.Summary.NetRevenue,
		TreasuryBalance:       in.TreasuryBalance,
		TreasuryBalanceStatus: in.TreasuryBalanceStatus,
	}

	if in.Summary.SettlementCount == 0 {
		return s, nil
	}

	total := in.Summary.SettlementCount

	s.ExecutionSuccess = percentage(in.Summary.SuccessfulCount, total)
	s.FinalizationRate = percentage(in.Summary.FinalizedCount, total)
	s.VerificationRate = percentage(in.Summary.VerifiedCount, total)
	s.EvidenceIntegrity = percentage(in.Summary.CFELLockedCount, total)
	s.SettlementSuccess = percentage(in.Summary.SuccessfulCount, total)

	return s, nil
}

func percentage(value, total uint64) uint64 {
	if total == 0 {
		return 0
	}
	return (value * 100) / total
}
