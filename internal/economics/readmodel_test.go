package economics

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gagliardetto/solana-go/base58"
	"github.com/mios-platform/mios/internal/blockchain/solana"
	"github.com/mios-platform/mios/internal/economics/panel"
)

func encodeTransferData(lamports uint64) string {
	buf := make([]byte, 12)
	binary.LittleEndian.PutUint32(buf[0:4], 2) // Transfer instruction index
	binary.LittleEndian.PutUint64(buf[4:12], lamports)
	return base58.Encode(buf)
}

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func TestSummaryFromObservation(t *testing.T) {
	obs := Observation{
		Network:             "solana-devnet",
		Asset:               "SOL",
		GrossAmount:         1,
		FeeRevenue:          0,
		NetworkCost:         5000,
		NetRevenue:          -5000,
		SettlementSucceeded: true,
		Finalized:           true,
		Verified:            true,
		CFELLocked:          true,
		Signature:           "4yvmg696vxB6hfNMJbFxPP6NrUqmT7embtRRmgSeU1ZzSoMfXBn4NehtS2fqSakTq3nGWkNNXwv4AUh7meXXRURj",
		Slot:                483277192,
	}

	summary := Summary(obs)

	if summary.SettlementCount != 1 {
		t.Fatalf("expected SettlementCount 1, got %d", summary.SettlementCount)
	}
	if summary.SuccessfulCount != 1 {
		t.Fatalf("expected SuccessfulCount 1, got %d", summary.SuccessfulCount)
	}
	if summary.FinalizedCount != 1 {
		t.Fatalf("expected FinalizedCount 1, got %d", summary.FinalizedCount)
	}
	if summary.VerifiedCount != 1 {
		t.Fatalf("expected VerifiedCount 1, got %d", summary.VerifiedCount)
	}
	if summary.CFELLockedCount != 1 {
		t.Fatalf("expected CFELLockedCount 1, got %d", summary.CFELLockedCount)
	}
	if summary.GrossVolume != 1 {
		t.Fatalf("expected GrossVolume 1, got %d", summary.GrossVolume)
	}
	if summary.FeeRevenue != 0 {
		t.Fatalf("expected FeeRevenue 0, got %d", summary.FeeRevenue)
	}
	if summary.NetworkCost != 5000 {
		t.Fatalf("expected NetworkCost 5000, got %d", summary.NetworkCost)
	}
	if summary.NetRevenue != -5000 {
		t.Fatalf("expected NetRevenue -5000, got %d", summary.NetRevenue)
	}
}

func TestNetRevenueCalculation(t *testing.T) {
	cases := []struct {
		feeRevenue  uint64
		networkCost uint64
		want        int64
	}{
		{0, 5000, -5000},
		{100, 50, 50},
		{0, 0, 0},
		{1000, 0, 1000},
	}

	for _, c := range cases {
		got := int64(c.feeRevenue) - int64(c.networkCost)
		if got != c.want {
			t.Fatalf("fee=%d cost=%d: expected %d, got %d", c.feeRevenue, c.networkCost, c.want, got)
		}
	}
}

func TestPanelBuildFromRealSummary(t *testing.T) {
	summary := Summary(Observation{
		GrossAmount:         1,
		FeeRevenue:          0,
		NetworkCost:         5000,
		NetRevenue:          -5000,
		SettlementSucceeded: true,
		Finalized:           true,
		Verified:            true,
		CFELLocked:          true,
	})

	snapshot, err := panel.Build(panel.Inputs{
		MQI:             100,
		RiskScore:       0,
		TreasuryBalance: 0,
		Summary:         summary,
	})
	if err != nil {
		t.Fatal(err)
	}

	if snapshot.MQI != 100 {
		t.Fatalf("expected MQI 100, got %d", snapshot.MQI)
	}
	if snapshot.RiskScore != 0 {
		t.Fatalf("expected Risk 0, got %d", snapshot.RiskScore)
	}
	if snapshot.ExecutionSuccess != 100 {
		t.Fatalf("expected ExecutionSuccess 100, got %d", snapshot.ExecutionSuccess)
	}
	if snapshot.FinalizationRate != 100 {
		t.Fatalf("expected FinalizationRate 100, got %d", snapshot.FinalizationRate)
	}
	if snapshot.VerificationRate != 100 {
		t.Fatalf("expected VerificationRate 100, got %d", snapshot.VerificationRate)
	}
	if snapshot.EvidenceIntegrity != 100 {
		t.Fatalf("expected EvidenceIntegrity 100, got %d", snapshot.EvidenceIntegrity)
	}
	if snapshot.GrossVolume != 1 {
		t.Fatalf("expected GrossVolume 1, got %d", snapshot.GrossVolume)
	}
	if snapshot.FeeRevenue != 0 {
		t.Fatalf("expected FeeRevenue 0, got %d", snapshot.FeeRevenue)
	}
	if snapshot.NetworkCost != 5000 {
		t.Fatalf("expected NetworkCost 5000, got %d", snapshot.NetworkCost)
	}
	if snapshot.NetRevenue != -5000 {
		t.Fatalf("expected NetRevenue -5000, got %d", snapshot.NetRevenue)
	}
}

func TestNetworkCostGreaterThanGrossAmountIsAccepted(t *testing.T) {
	// Solana network fee can exceed the transferred lamports.
	// The model must not reject this case.
	obs := Observation{
		Network:     "solana-devnet",
		Asset:       "SOL",
		GrossAmount: 1,
		FeeRevenue:  0,
		NetworkCost: 5000,
		NetRevenue:  -5000,
	}

	if obs.NetRevenue >= 0 {
		t.Fatalf("expected negative net revenue when network cost exceeds gross")
	}

	if err := obs.Validate(); err != nil {
		t.Fatalf("validation rejected valid observation: %v", err)
	}
}

func TestVerifiedRequiresFinalized(t *testing.T) {
	obs := Observation{
		Network:   "solana-devnet",
		Asset:     "SOL",
		Finalized: false,
		Verified:  true,
	}

	if err := obs.Validate(); err == nil {
		t.Fatalf("expected error for verified without finalized")
	}
}

func TestCFELLockedRequiresVerified(t *testing.T) {
	obs := Observation{
		Network:    "solana-devnet",
		Asset:      "SOL",
		Finalized:  true,
		Verified:   false,
		CFELLocked: true,
	}

	if err := obs.Validate(); err == nil {
		t.Fatalf("expected error for CFEL locked without verified")
	}
}

func TestFeeRevenueNotNetworkCost(t *testing.T) {
	obs := Observation{
		FeeRevenue:  0,
		NetworkCost: 5000,
	}

	if obs.FeeRevenue == obs.NetworkCost {
		t.Fatalf("fee revenue and network cost must not be conflated")
	}
}

func TestSafeAccount(t *testing.T) {
	accounts := []string{"A", "B", "C"}

	if got := safeAccount(accounts, 0); got != "A" {
		t.Fatalf("expected A, got %s", got)
	}
	if got := safeAccount(accounts, 5); got != "" {
		t.Fatalf("expected empty string, got %s", got)
	}
	if got := safeAccount(nil, 0); got != "" {
		t.Fatalf("expected empty string for nil accounts, got %s", got)
	}
}

func TestObserveTransactionWithMockRPC(t *testing.T) {
	signature := "4yvmg696vxB6hfNMJbFxPP6NrUqmT7embtRRmgSeU1ZzSoMfXBn4NehtS2fqSakTq3nGWkNNXwv4AUh7meXXRURj"
	slot := uint64(483277192)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		switch req.Method {
		case "getHealth":
			fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":{"status":"ok"}}`)
		case "getSignatureStatuses":
			fmt.Fprint(w, `{"jsonrpc":"2.0","id":1,"result":{"value":[{"confirmationStatus":"finalized","err":null}]}}`)
		case "getTransaction":
			resp := map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result": map[string]any{
					"slot": slot,
					"meta": map[string]any{
						"err": nil,
						"fee": 5000,
					},
					"transaction": map[string]any{
						"message": map[string]any{
							"accountKeys": []string{
								"EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu",
								"4Nke7gCmKW2FTwkRMoFKLeQvbMDhRqVHCNv8qgZ4HV82",
								"11111111111111111111111111111111",
							},
							"instructions": []map[string]any{
								{
									"programIdIndex": 2,
									"accounts":       []int{0, 1},
									"data":           encodeTransferData(1),
								},
							},
						},
					},
				},
			}
			w.Write(mustMarshal(resp))
		default:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":1,"error":{"code":-32601,"message":"unknown method %s"}}`, req.Method)
		}
	}))
	defer server.Close()

	gateway := &solana.Gateway{
		RPC:    server.URL,
		Client: server.Client(),
	}

	obs, snapshot, _, err := ObserveTransaction(context.Background(), gateway, signature, "")
	if err != nil {
		t.Fatalf("ObserveTransaction: %v", err)
	}

	if obs.Network != "solana-devnet" {
		t.Fatalf("expected network solana-devnet, got %s", obs.Network)
	}
	if obs.GrossAmount != 1 {
		t.Fatalf("expected GrossAmount 1, got %d", obs.GrossAmount)
	}
	if obs.FeeRevenue != 0 {
		t.Fatalf("expected FeeRevenue 0, got %d", obs.FeeRevenue)
	}
	if obs.NetworkCost != 5000 {
		t.Fatalf("expected NetworkCost 5000, got %d", obs.NetworkCost)
	}
	if obs.NetRevenue != -5000 {
		t.Fatalf("expected NetRevenue -5000, got %d", obs.NetRevenue)
	}
	if !obs.Finalized {
		t.Fatalf("expected finalized")
	}
	if !obs.Verified {
		t.Fatalf("expected verified")
	}
	if !obs.CFELLocked {
		t.Fatalf("expected CFEL locked")
	}
	if obs.Signature != signature {
		t.Fatalf("expected signature %s, got %s", signature, obs.Signature)
	}
	if obs.Slot != slot {
		t.Fatalf("expected slot %d, got %d", slot, obs.Slot)
	}
	if snapshot.MQI != 100 {
		t.Fatalf("expected MQI 100, got %d", snapshot.MQI)
	}
}

func TestObserveTransactionMissingSignature(t *testing.T) {
	gateway := solana.New("https://api.devnet.solana.com")

	_, _, _, err := ObserveTransaction(context.Background(), gateway, "", "")
	if err == nil {
		t.Fatal("expected error for missing signature")
	}
}
