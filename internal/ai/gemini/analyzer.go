package gemini

import (
	"context"

	"github.com/mios-platform/mios/internal/economics"
	"github.com/mios-platform/mios/internal/economics/mqi"
	"github.com/mios-platform/mios/internal/economics/panel"
)

// Analyzer, ekonomik okuma modeli sonuçlarını Gemini denetçi girdisine
// çeviren ve değerlendiren yardımcıdır.
type Analyzer struct {
	client *Client
}

// NewAnalyzer, çevre değişkeninden yeni bir denetçi oluşturur.
func NewAnalyzer(ctx context.Context) (*Analyzer, error) {
	client, err := NewClientFromEnv(ctx)
	if err != nil {
		return nil, err
	}
	return &Analyzer{client: client}, nil
}

// AnalyzeSnapshot, gözlem, panel snapshot ve MQI skorunu Gemini'ye
// denetim için gönderir.
func (a *Analyzer) AnalyzeSnapshot(ctx context.Context, obs economics.Observation, snapshot panel.Snapshot, score mqi.Score) (AuditReport, error) {
	input := AuditInput{
		Network:      obs.Network,
		Signature:    obs.Signature,
		Slot:         obs.Slot,
		Finalized:    obs.Finalized,
		Verified:     obs.Verified,
		CFELLocked:   obs.CFELLocked,
		GrossAmount:  obs.GrossAmount,
		FeeRevenue:   obs.FeeRevenue,
		NetworkCost:  obs.NetworkCost,
		NetRevenue:   obs.NetRevenue,
		MQI:          snapshot.MQI,
		RiskScore:    snapshot.RiskScore,
		EvidenceID:   obs.CFELRecordID,
		CFELRecordID: obs.CFELRecordID,
	}

	return a.client.Analyze(ctx, input)
}
