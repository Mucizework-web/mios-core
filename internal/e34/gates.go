package e34

import (
	"os"
	"strings"
)

// Gate, E-34 mainnet readiness gate'lerinden birini temsil eder.
type Gate struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Source  string `json:"source"`
	Reason  string `json:"reason"`
}

// Gate status sabitleri.
const (
	Pass          = "PASS"
	Fail          = "FAIL"
	Blocked       = "BLOCKED"
	NotConfigured = "NOT_CONFIGURED"
)

// Registry, E-34 readiness gate'lerinin gerçek durumunu döndürür.
// E-34 yalnızca bütün zorunlu gate'ler PASS olduğunda açılabilir.
func Registry() []Gate {
	return []Gate{
		{
			ID:     "E34-01",
			Name:   "MAINNET_RPC",
			Status: mainnetRPCStatus(),
			Source: "ENV",
			Reason: "MIOS_SOLANA_RPC veya SOLANA_RPC_URL mainnet iceriyorsa PASS; aksi halde konfigure degil",
		},
		{
			ID:     "E34-02",
			Name:   "PRIVATE_RPC",
			Status: privateRPCStatus(),
			Source: "ENV",
			Reason: "SOLANA_PRIVATE_RPC_URL veya PRIVATE_RPC_URL konfigure edilmeli",
		},
		{
			ID:     "E34-03",
			Name:   "PRODUCTION_KEY_MANAGEMENT",
			Status: NotConfigured,
			Source: "POLICY",
			Reason: "Production key yonetim sistemi konfigure edilmedi",
		},
		{
			ID:     "E34-04",
			Name:   "SECURITY_REVIEW",
			Status: Blocked,
			Source: "PROCESS",
			Reason: "E-33 sonrasi bagimsiz guvenlik incelemesi tamamlanmadi",
		},
		{
			ID:     "E34-05",
			Name:   "GOVERNANCE_APPROVAL",
			Status: Blocked,
			Source: "PROCESS",
			Reason: "Mainnet governance onayi verilmedi",
		},
		{
			ID:     "E34-06",
			Name:   "OPERATIONAL_SIGNOFF",
			Status: Blocked,
			Source: "PROCESS",
			Reason: "Operasyonel imza ve roll-back plan onaylanmadi",
		},
		{
			ID:     "E34-07",
			Name:   "MAINNET_SIMULATION",
			Status: Blocked,
			Source: "SOLANA_RPC",
			Reason: "Mainnet aginda simulation calistirilamadi (mainnet kapali)",
		},
		{
			ID:     "E34-08",
			Name:   "MAINNET_VERIFICATION",
			Status: Blocked,
			Source: "SOLANA_RPC",
			Reason: "Mainnet transaction verification yapilamadi",
		},
		{
			ID:     "E34-09",
			Name:   "MONITORING",
			Status: NotConfigured,
			Source: "INFRA",
			Reason: "Production monitoring stack konfigure edilmedi",
		},
		{
			ID:     "E34-10",
			Name:   "INCIDENT_RESPONSE",
			Status: NotConfigured,
			Source: "POLICY",
			Reason: "Incident response plani konfigure edilmedi",
		},
		{
			ID:     "E34-11",
			Name:   "EVIDENCE_RETENTION",
			Status: Pass,
			Source: "INTERNAL_LEDGER",
			Reason: "P2 CFEL evidence dosyasi ve audit hash chain mevcut",
		},
		{
			ID:     "E34-12",
			Name:   "ROLLBACK_PLAN",
			Status: NotConfigured,
			Source: "POLICY",
			Reason: "Rollback / acil durum plani konfigure edilmedi",
		},
	}
}

// Status, E-34'un genel durumunu verir.
// Bir gate dahi PASS degilse BLOCKED.
func Status() string {
	for _, g := range Registry() {
		if g.Status != Pass {
			return Blocked
		}
	}
	return Pass
}

// Summary, gate durumlarinin sayisini verir.
func Summary() map[string]int {
	out := map[string]int{}
	for _, g := range Registry() {
		out[g.Status]++
	}
	return out
}

func mainnetRPCStatus() string {
	rpc := os.Getenv("MIOS_SOLANA_RPC")
	if rpc == "" {
		rpc = os.Getenv("SOLANA_RPC_URL")
	}
	if rpc == "" {
		return NotConfigured
	}
	if strings.Contains(rpc, "mainnet") {
		return Pass
	}
	return NotConfigured
}

func privateRPCStatus() string {
	if os.Getenv("SOLANA_PRIVATE_RPC_URL") != "" || os.Getenv("PRIVATE_RPC_URL") != "" {
		return Pass
	}
	return NotConfigured
}
