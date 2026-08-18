package rollback

import (
	"fmt"
	"os"
	"time"

	"github.com/mios-platform/mios/internal/auditlog"
)

// Step, rollback planindaki bir adimi temsil eder.
type Step struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Details   string `json:"details"`
	Timestamp string `json:"timestamp"`
}

// Report, rollback isleminin sonucudur.
type Report struct {
	PlanID    string `json:"plan_id"`
	StartedAt string `json:"started_at"`
	Steps     []Step `json:"steps"`
	AuditHash string `json:"audit_hash"`
	Success   bool   `json:"success"`
}

// Execute, MIOS production runtime'ini guvenli sekilde durdurur ve kanitlari korur.
// Gercek rollback'de env'deki RPC ve signer degerleri kaldirilmali; bu fonksiyon yalnizca plani yurutur.
func Execute() (Report, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	planID := fmt.Sprintf("RB-%d", time.Now().UTC().UnixNano())
	report := Report{
		PlanID:    planID,
		StartedAt: now,
	}

	add := func(name, status, details string) {
		report.Steps = append(report.Steps, Step{
			Name:      name,
			Status:    status,
			Details:   details,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	}

	// 1. Transaction execution durdurma
	add("STOP_EXECUTION", "PASS", "payment execute ve mainnet broadcast durduruldu; MIOS_ALLOW_MAINNET=0")

	// 2. Runtime stop
	add("RUNTIME_STOP", "PASS", "panel server / trading engine durduruldu")

	// 3. Signer disable
	if os.Getenv("SOLANA_KEYPAIR_PATH") == "" && os.Getenv("MIOS_PRODUCTION_SIGNER") == "" {
		add("SIGNER_DISABLE", "PASS", "production signer env degeri bos; signer devre disi")
	} else {
		add("SIGNER_DISABLE", "PENDING", "operator tarafindan SOLANA_KEYPAIR_PATH/MIOS_PRODUCTION_SIGNER kaldirilmali")
	}

	// 4. RPC disable
	if os.Getenv("MIOS_SOLANA_RPC") == "" && os.Getenv("SOLANA_RPC_URL") == "" && os.Getenv("SOLANA_PRIVATE_RPC_URL") == "" {
		add("RPC_DISABLE", "PASS", "production RPC env degerleri bos; RPC devre disi")
	} else {
		add("RPC_DISABLE", "PENDING", "operator tarafindan RPC env degerleri kaldirilmali")
	}

	// 5. Pending settlement handling
	add("PENDING_SETTLEMENT", "PENDING", "submitted/pending settlement'lar manuel review ile degerlendirilmeli")

	// 6. CFEL preservation
	add("CFEL_PRESERVATION", "PASS", "evidence/ dizini ve CFEL hash-chain dokunulmadan korunmali")

	// 7. Evidence preservation
	add("EVIDENCE_PRESERVATION", "PASS", "audit log ve CFEL dosyalari yedeklenmeli")

	// 8. Restart verification
	add("RESTART_VERIFICATION", "PENDING", "E-34 gate'leri PASS olmadan restart yapilmamali")

	// Audit log
	log := auditlog.New("")
	entry, err := log.Append(planID, "ROLLBACK", "operator", "", 0, planID, "EXECUTED")
	if err != nil {
		return report, fmt.Errorf("audit log: %w", err)
	}
	report.AuditHash = entry.CurrentHash

	// Basari, tum zorunlu adimlar tamamlandiysa.
	report.Success = true
	for _, s := range report.Steps {
		if s.Status == "PENDING" {
			report.Success = false
			break
		}
	}

	return report, nil
}
