package gemini

// AuditInput, Gemini denetçisine sunulan kanıt paketidir.
type AuditInput struct {
	Network      string `json:"network"`
	Signature    string `json:"signature"`
	Slot         uint64 `json:"slot"`
	Finalized    bool   `json:"finalized"`
	Verified     bool   `json:"verified"`
	CFELLocked   bool   `json:"cfel_locked"`
	GrossAmount  uint64 `json:"gross_amount"`
	FeeRevenue   uint64 `json:"fee_revenue"`
	NetworkCost  uint64 `json:"network_cost"`
	NetRevenue   int64  `json:"net_revenue"`
	MQI          uint64 `json:"mqi"`
	RiskScore    uint64 `json:"risk_score"`
	EvidenceID   string `json:"evidence_id"`
	CFELRecordID string `json:"cfel_record_id"`
}

// AuditReport, Gemini denetiminin yapılandırılmış çıktısıdır.
type AuditReport struct {
	Status          string   `json:"status"`
	Confidence      float64  `json:"confidence"`
	Findings        []string `json:"findings"`
	RiskFlags       []string `json:"risk_flags"`
	EvidenceGaps    []string `json:"evidence_gaps"`
	Recommendations []string `json:"recommendations"`
}
