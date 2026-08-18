package eladl

type Inputs struct {
	MQI               uint64
	RiskScore         uint64
	ExecutionSuccess  uint64
	FinalizationRate  uint64
	VerificationRate  uint64
	EvidenceIntegrity uint64
	SettlementSuccess uint64
	CFELLockedCount   uint64
}

type ZulumScore struct {
	Wash         uint64 `json:"wash_score"`
	Rug          uint64 `json:"rug_score"`
	Manipulation uint64 `json:"manipulation_score"`
	Composite    uint64 `json:"composite_score"`
	Level        string `json:"risk_level"`
}

type Decision struct {
	Zulum    ZulumScore `json:"zulum_score"`
	Decision string     `json:"decision"`
	Reason   string     `json:"reason"`
}
