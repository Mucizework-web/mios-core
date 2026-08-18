package mqi

type EconomicMetrics struct {
	GrossVolume      uint64 `json:"gross_volume"`
	NetworkCost      uint64 `json:"network_cost"`
	MIOSFeeRevenue   uint64 `json:"mios_fee_revenue"`
	NetSettlement    uint64 `json:"net_settlement"`
	VerifiedVolume   uint64 `json:"verified_volume"`
	TransactionCount uint64 `json:"transaction_count"`

	ExecutionSuccessRate  uint64 `json:"execution_success_rate"`
	FinalizationRate      uint64 `json:"finalization_rate"`
	VerificationRate      uint64 `json:"verification_rate"`
	SettlementSuccessRate uint64 `json:"settlement_success_rate"`

	RiskScore uint64 `json:"risk_score"`
	MQI       uint64 `json:"mqi"`
}

func BuildEconomicMetrics(
	gross uint64,
	networkCost uint64,
	miosFee uint64,
	net uint64,
	verified uint64,
	count uint64,
	executionSuccess uint64,
	finalized uint64,
	verification uint64,
	settlementSuccess uint64,
	riskScore uint64,
	mqi uint64,
) EconomicMetrics {
	return EconomicMetrics{
		GrossVolume:           gross,
		NetworkCost:           networkCost,
		MIOSFeeRevenue:        miosFee,
		NetSettlement:         net,
		VerifiedVolume:        verified,
		TransactionCount:      count,
		ExecutionSuccessRate:  executionSuccess,
		FinalizationRate:      finalized,
		VerificationRate:      verification,
		SettlementSuccessRate: settlementSuccess,
		RiskScore:             riskScore,
		MQI:                   mqi,
	}
}
