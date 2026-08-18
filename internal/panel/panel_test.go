package panel

import (
	"strings"
	"testing"
)

func TestRegistryNoMockVerified(t *testing.T) {
	for _, p := range Registry() {
		if p.Status == "VERIFIED" {
			if !p.Readmodel && !p.SolanaRPC && !p.InternalLedger {
				t.Fatalf("%s: VERIFIED panel has no real data source", p.Name)
			}
			if p.CFEL && !p.Verification {
				t.Fatalf("%s: CFEL true but verification missing", p.Name)
			}
			if p.Source == "" || strings.Contains(p.Source, "UNKNOWN") {
				t.Fatalf("%s: VERIFIED panel has invalid source", p.Name)
			}
		}
	}
}

func TestNotVerifiedPanels(t *testing.T) {
	list := NotVerifiedPanels()
	for _, p := range list {
		if p.Status == "VERIFIED" {
			t.Fatalf("NotVerifiedPanels contains VERIFIED panel: %s", p.Name)
		}
	}
}

func TestTableText(t *testing.T) {
	text := TableText(Registry())
	if !strings.Contains(text, "PANEL") {
		t.Fatal("table header missing")
	}
}
