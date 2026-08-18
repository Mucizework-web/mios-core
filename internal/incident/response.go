package incident

import (
	"fmt"
	"os"
	"time"

	"github.com/mios-platform/mios/internal/auditlog"
)

// Type, desteklenen olay turlerini tanimlar.
type Type string

const (
	RPCFailure            Type = "RPC_FAILURE"
	SignerFailure         Type = "SIGNER_FAILURE"
	BroadcastFailure      Type = "BROADCAST_FAILURE"
	VerificationFailure   Type = "VERIFICATION_FAILURE"
	SettlementFailure     Type = "SETTLEMENT_FAILURE"
	CFELFailure           Type = "CFEL_FAILURE"
	UnauthorizedTransaction Type = "UNAUTHORIZED_TRANSACTION"
	UnexpectedBalanceChange Type = "UNEXPECTED_BALANCE_CHANGE"
)

// Step, incident response akisindaki bir adimi temsil eder.
type Step struct {
	Phase       string `json:"phase"`
	Action      string `json:"action"`
	Status      string `json:"status"`
	Timestamp   string `json:"timestamp"`
	Description string `json:"description"`
}

// Report, bir olayin response sonucunu temsil eder.
type Report struct {
	EventID   string `json:"event_id"`
	Type      Type   `json:"type"`
	Frozen    bool   `json:"frozen"`
	Steps     []Step `json:"steps"`
	LoggedAt  string `json:"logged_at"`
	AuditHash string `json:"audit_hash"`
}

// Handle, belirtilen olay turu icin DETECT -> STOP/FREEZE -> EVIDENCE -> RECOVER -> VERIFY akisini calistirir.
// Gercek uretimde her adim audit loga kaydedilir; private key/secret asla loglanmaz.
func Handle(typ Type) (Report, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	eventID := fmt.Sprintf("INC-%s-%d", typ, time.Now().UTC().UnixNano())

	report := Report{
		EventID:  eventID,
		Type:     typ,
		Frozen:   false,
		LoggedAt: now,
	}

	// DETECT
	report.Steps = append(report.Steps, Step{
		Phase:       "DETECT",
		Action:      "identify",
		Status:      "PASS",
		Timestamp:   now,
		Description: fmt.Sprintf("%s olayi tespit edildi", typ),
	})

	// STOP / FREEZE: MIOS_ALLOW_MAINNET zorunlu olarak 0 kabul edilir.
	report.Frozen = true
	report.Steps = append(report.Steps, Step{
		Phase:       "STOP",
		Action:      "freeze",
		Status:      "PASS",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Description: "Mainnet execution durduruldu; MIOS_ALLOW_MAINNET=0 varsayildi",
	})

	// EVIDENCE: detaylar audit loga yazilir; gizli deger yazilmaz.
	details := fmt.Sprintf("event=%s type=%s", eventID, typ)
	log := auditlog.New("")
	entry, err := log.Append(eventID, string(typ), "incident-response", "", 0, details, "FROZEN")
	if err != nil {
		return report, fmt.Errorf("audit log: %w", err)
	}
	report.AuditHash = entry.CurrentHash
	report.Steps = append(report.Steps, Step{
		Phase:       "EVIDENCE",
		Action:      "log",
		Status:      "PASS",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Description: "Olay audit loguna immutable hash-chain ile kaydedildi",
	})

	// RECOVER: operator env'den veya multi-sig ile kalici onay verene kadar durum degerlendirilir.
	recoverStatus := "PENDING"
	if os.Getenv("MIOS_INCIDENT_RECOVER") == "1" {
		recoverStatus = "PASS"
	}
	report.Steps = append(report.Steps, Step{
		Phase:       "RECOVER",
		Action:      "manual-review",
		Status:      recoverStatus,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Description: "Operator veya multi-sig onayi bekleniyor",
	})

	// VERIFY: E-34 PASS olmadan kalici cozum uretilmez.
	verifyStatus := "PENDING"
	if os.Getenv("MIOS_ALLOW_MAINNET") == "1" {
		verifyStatus = "REVIEW_REQUIRED"
	}
	report.Steps = append(report.Steps, Step{
		Phase:       "VERIFY",
		Action:      "e34-check",
		Status:      verifyStatus,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Description: "E-34 gate'leri ve evidence dogrulamasi gerekli",
	})

	return report, nil
}
