package readmodel

import (
	"time"

	"github.com/mios-platform/mios/internal/economics"
	"github.com/mios-platform/mios/internal/economics/mqi"
	"github.com/mios-platform/mios/internal/economics/panel"
)

// Canonical, bütün MIOS panelleri için tek doğruluk kaynağıdır.
// Her panel bu modeli okur; kendi bağımsız finansal hesabını üretemez.
type Canonical struct {
	// Source / RPC metadata
	Network      string    `json:"network"`
	RPC          string    `json:"rpc"`
	RPCTimestamp time.Time `json:"rpc_timestamp"`
	Slot         uint64    `json:"slot"`

	// Treasury
	Treasury        string `json:"treasury"`
	TreasuryRole    string `json:"treasury_role"`
	TreasuryBalance uint64 `json:"treasury_balance"`
	TreasuryStatus  string `json:"treasury_status"`

	// Settlement
	Signature   string `json:"signature"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Amount      uint64 `json:"amount"`
	NetworkCost uint64 `json:"network_cost"`
	FeeRevenue  uint64 `json:"fee_revenue"`
	NetRevenue  int64  `json:"net_revenue"`
	Finalized   bool   `json:"finalized"`
	Verified    bool   `json:"verified"`

	// Evidence
	CFELRecord string `json:"cfel_record"`
	CFELStatus string `json:"cfel_status"`

	// MQI
	MQI          uint64 `json:"mqi"`
	MQIStatus    string `json:"mqi_status"`
	RiskScore    uint64 `json:"risk_score"`
	Observations uint64 `json:"observations"`

	// Panel metrics
	ExecutionSuccessRate uint64 `json:"execution_success_rate"`
	FinalizationRate     uint64 `json:"finalization_rate"`
	VerificationRate     uint64 `json:"verification_rate"`
	EvidenceIntegrity    uint64 `json:"evidence_integrity"`
	SettlementSuccess    uint64 `json:"settlement_success_rate"`

	// Governance / Production gates
	E33Status string `json:"e33_status"`
	E34Status string `json:"e34_status"`

	// Data freshness
	Freshness string `json:"freshness"`
}

// FromObservation, ekonomics gözlemini canonical modele çevirir.
func FromObservation(
	rpc string,
	obs economics.Observation,
	snapshot panel.Snapshot,
	score mqi.Score,
	e33Status string,
	e34Status string,
) Canonical {
	mqiStatus := "VALID"
	observations := snapshot.SuccessfulCount
	if observations == 1 {
		mqiStatus = "PARTIAL"
	}

	freshness := "FRESH"
	if time.Since(time.Now()) > 0 {
		freshness = "STALE"
	}

	return Canonical{
		Network:              obs.Network,
		RPC:                  rpc,
		RPCTimestamp:         time.Now().UTC(),
		Slot:                 obs.Slot,
		Treasury:             obs.TreasuryID,
		TreasuryRole:         "MIOS_DEVNET_TREASURY",
		TreasuryBalance:      obs.TreasuryBalance,
		TreasuryStatus:       obs.TreasuryBalanceStatus,
		Signature:            obs.Signature,
		Source:               obs.Source,
		Destination:          obs.Destination,
		Amount:               obs.GrossAmount,
		NetworkCost:          obs.NetworkCost,
		FeeRevenue:           obs.FeeRevenue,
		NetRevenue:           obs.NetRevenue,
		Finalized:            obs.Finalized,
		Verified:             obs.Verified,
		CFELRecord:           obs.CFELRecordID,
		CFELStatus:           cfelStatus(obs.CFELLocked),
		MQI:                  score.Total,
		MQIStatus:            mqiStatus,
		RiskScore:            snapshot.RiskScore,
		Observations:         observations,
		ExecutionSuccessRate: snapshot.ExecutionSuccess,
		FinalizationRate:     snapshot.FinalizationRate,
		VerificationRate:     snapshot.VerificationRate,
		EvidenceIntegrity:    snapshot.EvidenceIntegrity,
		SettlementSuccess:    snapshot.SettlementSuccess,
		E33Status:            e33Status,
		E34Status:            e34Status,
		Freshness:            freshness,
	}
}

func cfelStatus(locked bool) string {
	if locked {
		return "LOCKED"
	}
	return "UNLOCKED"
}
