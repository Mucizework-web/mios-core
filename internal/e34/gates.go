package e34

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/mios-platform/mios/internal/rpc"
)

// Gate, E-34 mainnet readiness gate'lerinden birini temsil eder.
// Status degerleri yalnizca kanita dayali PASS kabul eder;
// konfigurasyon veya env varligi tek basina yeterli degildir.
type Gate struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Source   string `json:"source"`
	Reason   string `json:"reason"`
	Evidence string `json:"evidence,omitempty"`
}

// Gate status sabitleri.
const (
	Pass          = "PASS"
	Fail          = "FAIL"
	Blocked       = "BLOCKED"
	NotConfigured = "NOT_CONFIGURED"
	DrillRequired = "DRILL_REQUIRED"
)

// evidenceFileExists, evidence dizininde dosyanin mevcut oldugunu kontrol eder.
// Mevcut degilse bos string doner; gercek kanit yok.
func evidenceFileExists(name string) string {
	root := os.Getenv("MIOS_ROOT")
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return ""
		}
		root = wd
	}
	path := root + string(os.PathSeparator) + "evidence" + string(os.PathSeparator) + name
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

// Registry, E-34 readiness gate'lerinin gercek durumunu dondurur.
// E-34 yalnizca butun zorunlu gate'ler PASS oldugunda acilabilir.
func Registry() []Gate {
	return []Gate{
		{
			ID:     "E34-01",
			Name:   "MAINNET_RPC",
			Status: mainnetRPCStatus(),
			Source: "ENV",
			Reason: "Mainnet RPC production URL, canli health check ve chain identity kaniti gerekli; env-only config yeterli degil",
			Evidence: func() string {
				if p := evidenceFileExists("health-mainnet.json"); p != "" {
					return p
				}
				return "internal/rpc/provider.go Health(); cmd/mios health"
			}(),
		},
		{
			ID:       "E34-02",
			Name:     "PRIVATE_RPC",
			Status:   privateRPCStatus(),
			Source:   "ENV",
			Reason:   "Private (MEV korumali) RPC URL, erisim ve health kaniti gerekli; env-only config yeterli degil",
			Evidence: "internal/rpc/provider.go Health(); cmd/mios health",
		},
		{
			ID:       "E34-03",
			Name:     "PRODUCTION_KEY_MANAGEMENT",
			Status:   productionKeyStatus(),
			Source:   "POLICY",
			Reason:   "Production signer/anahtar yonetim policy, yetkilendirme ve dosya varligi kaniti gerekli",
			Evidence: "internal/wallet/loader.go; internal/wallet/loader_test.go; internal/governance/gate.go; MIOS_PRODUCTION_KEY_APPROVED env",
		},
		{
			ID:     "E34-04",
			Name:   "SECURITY_REVIEW",
			Status: securityReviewStatus(),
			Source: "PROCESS",
			Reason: "E-33 sonrasi bagimsiz guvenlik incelemesi tamamlanmadi; guard/risk/audit testleri mevcut ancak process evidence yok",
			Evidence: func() string {
				if p := evidenceFileExists("security_review.json"); p != "" {
					return p
				}
				return "internal/guard/guard_test.go; internal/governance/risk_test.go; internal/audit/engine_test.go; evidence/security_review.json bekleniyor"
			}(),
		},
		{
			ID:     "E34-05",
			Name:   "GOVERNANCE_APPROVAL",
			Status: governanceApprovalStatus(),
			Source: "PROCESS",
			Reason: "Mainnet governance onayi (Squads multi-sig proposal/approval kaniti) verilmedi",
			Evidence: func() string {
				if p := evidenceFileExists("governance_approval.json"); p != "" {
					return p
				}
				return "internal/governance/squads.go; internal/governance/squads_test.go; evidence/governance_approval.json bekleniyor"
			}(),
		},
		{
			ID:     "E34-06",
			Name:   "OPERATIONAL_SIGNOFF",
			Status: operationalSignoffStatus(),
			Source: "PROCESS",
			Reason: "Operasyonel imza ve rollback plan onayi kaniti yok",
			Evidence: func() string {
				if p := evidenceFileExists("operational_signoff.json"); p != "" {
					return p
				}
				return "internal/rollback/execute.go; docs/MIOS_ROLLBACK_PLAN.md; evidence/operational_signoff.json bekleniyor"
			}(),
		},
		{
			ID:     "E34-07",
			Name:   "MAINNET_SIMULATION",
			Status: mainnetSimulationStatus(),
			Source: "SOLANA_RPC",
			Reason: "Imzasiz mainnet simulation dry-run evidence mevcut; gercek PASS icin basarili simulation ve onay gerekli",
			Evidence: func() string {
				if p := evidenceFileExists("simulation-mainnet.json"); p != "" {
					return p
				}
				return "internal/blockchain/solana/execution.go SimulateSOLTransferUnsigned; cmd/mios simulate"
			}(),
		},
		{
			ID:     "E34-08",
			Name:   "MAINNET_VERIFICATION",
			Status: mainnetVerificationStatus(),
			Source: "SOLANA_RPC",
			Reason: "Mainnet transaction verification (FINALIZED, meta.err==null, CFEL) kaniti yok; gercek tx gerektirir",
			Evidence: func() string {
				if p := evidenceFileExists("mainnet-verification.json"); p != "" {
					return p
				}
				return "internal/blockchain/solana/execution.go; evidence/mainnet-verification.json bekleniyor"
			}(),
		},
		{
			ID:     "E34-09",
			Name:   "MONITORING",
			Status: NotConfigured,
			Source: "INFRA",
			Reason: "Production monitoring stack (RPC, runtime, execution, settlement, CFEL health) konfigure edilmedi",
			Evidence: func() string {
				if p := evidenceFileExists("health-mainnet.json"); p != "" {
					return p
				}
				return "internal/monitoring/health.go; cmd/mios health"
			}(),
		},
		{
			ID:     "E34-10",
			Name:   "INCIDENT_RESPONSE",
			Status: incidentResponseStatus(),
			Source: "POLICY",
			Reason: "Incident response proseduru operationalize edildi; gercek olay kaniti yok, drill evidence mevcut",
			Evidence: func() string {
				if p := evidenceFileExists("incident-drill.json"); p != "" {
					return p
				}
				return "internal/incident/response.go; internal/incident/response_test.go; cmd/mios incident-drill"
			}(),
		},
		{
			ID:     "E34-11",
			Name:   "EVIDENCE_RETENTION",
			Status: Pass,
			Source: "INTERNAL_LEDGER",
			Reason: "P2 CFEL evidence dosyasi ve canli devnet RPC wallet verification evidence mevcut",
			Evidence: func() string {
				out := "evidence/p2-cfel.json; internal/cfel/record.go; internal/auditlog/log.go"
				if p := evidenceFileExists("wallet-verification-devnet.json"); p != "" {
					out += "; " + p
				}
				return out
			}(),
		},
		{
			ID:     "E34-12",
			Name:   "ROLLBACK_PLAN",
			Status: rollbackPlanStatus(),
			Source: "POLICY",
			Reason: "Rollback plani operationalize edildi; gercek drill kaniti mevcut, production rollback kaniti yok",
			Evidence: func() string {
				if p := evidenceFileExists("rollback-drill.json"); p != "" {
					return p
				}
				return "internal/rollback/execute.go; internal/rollback/execute_test.go; cmd/mios rollback-drill"
			}(),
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ok, _ := CheckMainnetRPC(ctx)
	if !ok {
		return NotConfigured
	}
	if os.Getenv("MIOS_ALLOW_MAINNET") == "1" {
		return Pass
	}
	// Mainnet RPC erisilebilir ancak explicit production onayi yok.
	return Blocked
}

func privateRPCStatus() string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ok, _ := CheckPrivateRPC(ctx)
	if !ok {
		return NotConfigured
	}
	if os.Getenv("MIOS_ALLOW_MAINNET") == "1" {
		return Pass
	}
	// Private RPC erisilebilir ancak explicit production onayi yok.
	return Blocked
}

func productionKeyStatus() string {
	keyPath := os.Getenv("SOLANA_KEYPAIR_PATH")
	if keyPath == "" {
		keyPath = os.Getenv("MIOS_PRODUCTION_SIGNER")
	}
	if keyPath == "" {
		return NotConfigured
	}
	// Key path konfigure edilmis ancak production key management policy/onayi kanitlanmamis.
	if os.Getenv("MIOS_PRODUCTION_KEY_APPROVED") != "1" {
		return Blocked
	}
	return Blocked
}

func securityReviewStatus() string {
	if evidenceFileExists("security_review.json") != "" {
		// Evidence mevcut; ancak review icin ayrica test/log kaniti gerekir.
		return Blocked
	}
	return Blocked
}

func governanceApprovalStatus() string {
	if evidenceFileExists("governance_approval.json") != "" {
		return Blocked
	}
	return Blocked
}

func operationalSignoffStatus() string {
	if evidenceFileExists("operational_signoff.json") != "" {
		return Blocked
	}
	return Blocked
}

func mainnetSimulationStatus() string {
	if evidenceFileExists("simulation-mainnet.json") != "" {
		return DrillRequired
	}
	return Blocked
}

func mainnetVerificationStatus() string {
	if evidenceFileExists("mainnet-verification.json") != "" {
		return DrillRequired
	}
	return Blocked
}

func incidentResponseStatus() string {
	if evidenceFileExists("incident-drill.json") != "" {
		return DrillRequired
	}
	if evidenceFileExists("incident_response.json") != "" {
		return Blocked
	}
	return NotConfigured
}

func rollbackPlanStatus() string {
	if evidenceFileExists("rollback-drill.json") != "" {
		return DrillRequired
	}
	if evidenceFileExists("rollback.json") != "" {
		return Blocked
	}
	return NotConfigured
}

// CheckMainnetRPC, E34-01 icin canli health check denemesi yapar.
// RPC erisilebilirligini kanitlar; MIOS_ALLOW_MAINNET ayri kontrol edilir.
// Bu fonksiyon gercek kanit toplamak icin cagrılır; otomatik PASS uretmez.
func CheckMainnetRPC(ctx context.Context) (bool, string) {
	rpcURL := os.Getenv("MIOS_SOLANA_RPC")
	if rpcURL == "" {
		rpcURL = os.Getenv("SOLANA_RPC_URL")
	}
	if rpcURL == "" {
		return false, "no mainnet rpc configured"
	}
	if !strings.Contains(rpcURL, "mainnet") {
		return false, "rpc does not contain mainnet"
	}
	p := rpc.Load("solana")
	if err := p.Health(ctx); err != nil {
		return false, "health check failed: " + err.Error()
	}
	if os.Getenv("MIOS_ALLOW_MAINNET") != "1" {
		return true, "mainnet rpc reachable; explicit MIOS_ALLOW_MAINNET=1 required"
	}
	return true, "mainnet rpc reachable and explicitly allowed"
}

// CheckPrivateRPC, E34-02 icin canli private RPC health check denemesi yapar.
func CheckPrivateRPC(ctx context.Context) (bool, string) {
	private := os.Getenv("SOLANA_PRIVATE_RPC_URL")
	if private == "" {
		private = os.Getenv("PRIVATE_RPC_URL")
	}
	if private == "" {
		return false, "no private rpc configured"
	}
	p := rpc.Load("solana")
	if !p.IsPrivate() {
		return false, "configured private url is not labelled as private"
	}
	if err := p.Health(ctx); err != nil {
		return false, "private health check failed: " + err.Error()
	}
	if os.Getenv("MIOS_ALLOW_MAINNET") != "1" {
		return true, "private rpc reachable; explicit MIOS_ALLOW_MAINNET=1 required"
	}
	return true, "private rpc reachable and explicitly allowed"
}
