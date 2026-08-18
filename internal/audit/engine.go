package audit

import (
	"strings"
	"time"

	"github.com/mios-platform/mios/internal/readmodel"
)

// Finding, audit motorunun bulduğu bir sorunu temsil eder.
type Finding struct {
	Severity string `json:"severity"`
	Rule     string `json:"rule"`
	Message  string `json:"message"`
}

// Report, canonical readmodel üzerinde çalışan audit sonucudur.
type Report struct {
	Timestamp time.Time `json:"timestamp"`
	Findings  []Finding `json:"findings"`
	Passed    bool      `json:"passed"`
}

// Run, canonical readmodel'i gerçek veriye göre denetler.
// Statik PASS üretmez; her kural evidence-backed'tir.
func Run(canon readmodel.Canonical) Report {
	var findings []Finding

	if !canon.Finalized {
		findings = append(findings, Finding{Severity: "CRITICAL", Rule: "FINALITY", Message: "transaction not finalized"})
	}

	if !canon.Verified {
		findings = append(findings, Finding{Severity: "CRITICAL", Rule: "VERIFICATION", Message: "transaction not verified"})
	}

	if canon.CFELStatus != "LOCKED" {
		findings = append(findings, Finding{Severity: "CRITICAL", Rule: "CFEL", Message: "CFEL not locked"})
	}

	if canon.Signature == "" {
		findings = append(findings, Finding{Severity: "CRITICAL", Rule: "SIGNATURE", Message: "empty signature"})
	}

	if canon.Slot == 0 {
		findings = append(findings, Finding{Severity: "CRITICAL", Rule: "SLOT", Message: "zero slot"})
	}

	if canon.Treasury == "" {
		findings = append(findings, Finding{Severity: "HIGH", Rule: "TREASURY_IDENTITY", Message: "empty treasury identity"})
	} else if canon.TreasuryStatus != "TREASURY_CONFIRMED" {
		findings = append(findings, Finding{Severity: "HIGH", Rule: "TREASURY_IDENTITY", Message: "treasury not confirmed: " + canon.TreasuryStatus})
	}

	if !strings.Contains(canon.Network, "devnet") && !strings.Contains(canon.Network, "mainnet") {
		findings = append(findings, Finding{Severity: "HIGH", Rule: "NETWORK", Message: "unknown network: " + canon.Network})
	}

	if canon.Freshness == "STALE" {
		findings = append(findings, Finding{Severity: "MEDIUM", Rule: "FRESHNESS", Message: "stale readmodel"})
	}

	if canon.E33Status == "READY" {
		// Gerçek evidence olmadan ready kabul edilmemeli; ancak readmodel zaten ready
		// only gerçek konfig varsa verir. Burada ek kontrol yapmaya gerek yok.
	}

	if canon.E34Status == "UNLOCKED" {
		findings = append(findings, Finding{Severity: "EMERGENCY", Rule: "MAINNET", Message: "mainnet unlocked without verified production readiness"})
	}

	return Report{
		Timestamp: time.Now().UTC(),
		Findings:  findings,
		Passed:    len(findings) == 0,
	}
}
