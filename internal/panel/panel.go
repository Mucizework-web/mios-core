package panel

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/mios-platform/mios/internal/e34"
)

type Panel struct {
	Name            string `json:"panel"`
	UI              string `json:"ui"`
	API             string `json:"api"`
	Readmodel       bool   `json:"readmodel"`
	SolanaRPC       bool   `json:"solana_rpc"`
	InternalLedger  bool   `json:"internal_ledger"`
	CFEL            bool   `json:"cfel"`
	Verification    bool   `json:"verification"`
	Source          string `json:"source"`
	Status          string `json:"status"`
	LastUpdate      string `json:"last_update"`
	Evidence        string `json:"evidence"`
}

// Registry, mevcut MIOS panel yapısını ve veri kaynaklarını tanımlar.
// VERIFIED yalnızca evidence/p2-cfel.json içindeki gerçek P2 kanıtları için verilir.
// Test pass, internal ledger veya kayıt yüklenmesi VERIFIED kabul edilmez.
func Registry() []Panel {
	now := time.Now().UTC().Format(time.RFC3339)
	p2Cfel := "evidence/p2-cfel.json; sig 3eBcgXxWqVBuUcBpDfzMJSEDy8J91dWdZscyFDyAJDDbXZtVc4HSCqtvsrXHJ1FYYdSxwfmLCW3P4Kp6ucv32ccD, slot 483544372, meta.err null"
	return []Panel{
		{
			Name:           "Treasury",
			UI:             "mios panel",
			API:            "internal/treasury",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: true,
			CFEL:           true,
			Verification:   true,
			Source:         "SOLANA_RPC + MIOS_READMODEL + INTERNAL_LEDGER",
			Status:         "VERIFIED",
			LastUpdate:     now,
			Evidence:       p2Cfel + "; treasury EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu, pre/post vault lamports",
		},
		{
			Name:           "Transfer / Settlement",
			UI:             "mios panel",
			API:            "internal/execution",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: true,
			CFEL:           true,
			Verification:   true,
			Source:         "SOLANA_RPC + MIOS_READMODEL + INTERNAL_LEDGER",
			Status:         "VERIFIED",
			LastUpdate:     now,
			Evidence:       p2Cfel + "; destination +1, actual_delta 1",
		},
		{
			Name:           "Squads Multisig",
			UI:             "mios squads / mios panel",
			API:            "internal/governance",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: true,
			CFEL:           true,
			Verification:   true,
			Source:         "SOLANA_RPC",
			Status:         "VERIFIED",
			LastUpdate:     now,
			Evidence:       p2Cfel + "; multisig_pda 2WpBTSGMY2cBf7y5fKHhtNBGTpcyw3arvRwdxmLKxu9X",
		},
		{
			Name:           "Approval / Governance",
			UI:             "mios squads / mios panel",
			API:            "internal/governance",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: false,
			CFEL:           true,
			Verification:   true,
			Source:         "SOLANA_RPC",
			Status:         "VERIFIED",
			LastUpdate:     now,
			Evidence:       p2Cfel + "; proposal_pda GhtHLdJPDSJciaj1zbHfiwBx3zT8RSL3pRhZQCd1qFPa",
		},
		{
			Name:           "Risk / Guard",
			UI:             "mios panel",
			API:            "internal/guard",
			Readmodel:      false,
			SolanaRPC:      false,
			InternalLedger: true,
			CFEL:           false,
			Verification:   false,
			Source:         "INTERNAL_LEDGER",
			Status:         "INSUFFICIENT_DATA",
			LastUpdate:     now,
			Evidence:       "Go tests PASS; on-chain governance proof bekleniyor",
		},
		{
			Name:           "Blockchain Verification",
			UI:             "mios panel",
			API:            "internal/blockchain/solana",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: false,
			CFEL:           false,
			Verification:   false,
			Source:         "SOLANA_RPC",
			Status:         "UNVERIFIED",
			LastUpdate:     now,
			Evidence:       "RPC okuma capability var; spesifik on-chain evidence bekleniyor",
		},
		{
			Name:           "CFEL / Evidence",
			UI:             "mios panel",
			API:            "internal/cfel",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: false,
			CFEL:           true,
			Verification:   true,
			Source:         "SOLANA_RPC + MIOS_READMODEL",
			Status:         "VERIFIED",
			LastUpdate:     now,
			Evidence:       p2Cfel + "; LOCKED",
		},
		{
			Name:           "Audit Log",
			UI:             "mios panel",
			API:            "internal/auditlog",
			Readmodel:      false,
			SolanaRPC:      false,
			InternalLedger: true,
			CFEL:           false,
			Verification:   false,
			Source:         "INTERNAL_LEDGER",
			Status:         "INSUFFICIENT_DATA",
			LastUpdate:     now,
			Evidence:       "Hash-chain test PASS; real incident evidence bekleniyor",
		},
		{
			Name:           "Readmodel",
			UI:             "mios readmodel / mios panel",
			API:            "internal/readmodel",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: true,
			CFEL:           false,
			Verification:   false,
			Source:         "SOLANA_RPC + MIOS_READMODEL",
			Status:         "INSUFFICIENT_DATA",
			LastUpdate:     now,
			Evidence:       "Go tests PASS; canonical build verified against known tx",
		},
		{
			Name:           "Economics / MQI",
			UI:             "mios economics / mios panel",
			API:            "internal/economics/panel",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: true,
			CFEL:           false,
			Verification:   false,
			Source:         "SOLANA_RPC + MIOS_READMODEL",
			Status:         "INSUFFICIENT_DATA",
			LastUpdate:     now,
			Evidence:       "Go tests PASS; MQI score from real tx required",
		},
		{
			Name:           "API",
			UI:             "mios panel",
			API:            "cmd/mios",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: true,
			CFEL:           true,
			Verification:   false,
			Source:         "INTERNAL_LEDGER",
			Status:         "INSUFFICIENT_DATA",
			LastUpdate:     now,
			Evidence:       "CLI komutlari mevcut; on-chain executed call evidence bekleniyor",
		},
		{
			Name:           "CLI / Terminal",
			UI:             "mios <command>",
			API:            "cmd/mios",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: true,
			CFEL:           false,
			Verification:   false,
			Source:         "INTERNAL_LEDGER",
			Status:         "INSUFFICIENT_DATA",
			LastUpdate:     now,
			Evidence:       "mios economics | readmodel | audit | discover | squads | payment execute commands available",
		},
		{
			Name:           "Wallets",
			UI:             "mios-server /api/wallets",
			API:            "internal/wallet",
			Readmodel:      false,
			SolanaRPC:      false,
			InternalLedger: true,
			CFEL:           false,
			Verification:   false,
			Source:         "INTERNAL_LEDGER",
			Status:         "UNVERIFIED",
			LastUpdate:     now,
			Evidence:       "MIOS Solana Devnet ve Internal Ledger cuzdan kayitlari yuklendi; ownership/balance RPC proof bekleniyor",
		},
		{
			Name:           "E-33 Devnet Settlement",
			UI:             "mios panel",
			API:            "internal/execution",
			Readmodel:      true,
			SolanaRPC:      true,
			InternalLedger: true,
			CFEL:           true,
			Verification:   true,
			Source:         "SOLANA_RPC + MIOS_READMODEL",
			Status:         "VERIFIED",
			LastUpdate:     now,
			Evidence:       p2Cfel + "; destination +1, CFEL LOCKED",
		},
		{
			Name:           "E-34 Mainnet Readiness",
			UI:             "mios panel",
			API:            "internal/e34",
			Readmodel:      false,
			SolanaRPC:      false,
			InternalLedger: false,
			CFEL:           false,
			Verification:   true,
			Source:         "POLICY + ENV",
			Status:         "BLOCKED",
			LastUpdate:     now,
			Evidence:       e34.Status() + "; gate matrix: " + gateSummary(e34.Summary()),
		},
	}
}

// gateSummary, E-34 gate'lerinin durum sayısını metin olarak döndürür.
func gateSummary(s map[string]int) string {
	return fmt.Sprintf("PASS=%d BLOCKED=%d NOT_CONFIGURED=%d", s[e34.Pass], s[e34.Blocked], s[e34.NotConfigured])
}

// NotVerifiedPanels, STATUS != VERIFIED olan panelleri döndürür.
func NotVerifiedPanels() []Panel {
	var out []Panel
	for _, p := range Registry() {
		if p.Status != "VERIFIED" {
			out = append(out, p)
		}
	}
	return out
}

// PrintMatrix, panelleri ve durumlarını okunabilir tablo olarak yazar.
func PrintMatrix(w *os.File, panels []Panel) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(panels)
}

// TableText, panelleri düz metin tablo olarak döndürür.
func TableText(panels []Panel) string {
	var s string
	s += fmt.Sprintf("%-24s %-22s %-24s %-10s %-10s %-10s %-10s %-10s %-10s\n", "PANEL", "UI", "API", "READMODEL", "SOLANA_RPC", "INT_LEDGER", "CFEL", "VERIF", "STATUS")
	for _, p := range panels {
		s += fmt.Sprintf("%-24s %-22s %-24s %-10t %-10t %-10t %-10t %-10t %-10s\n",
			p.Name, p.UI, p.API, p.Readmodel, p.SolanaRPC, p.InternalLedger, p.CFEL, p.Verification, p.Status)
	}
	return s
}
