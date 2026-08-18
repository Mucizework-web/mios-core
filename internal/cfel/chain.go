package cfel

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mios-platform/mios/internal/auditlog"
)

// LedgerPath, CFEL immutable ledger dosyasinin mutlak yolunu dondurur.
// MIOS_ROOT env yoksa calisma dizinini kullanir.
func LedgerPath() string {
	root := os.Getenv("MIOS_ROOT")
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return filepath.Join(os.TempDir(), "evidence", "cfel-ledger.jsonl")
		}
		root = wd
	}
	return filepath.Join(root, "evidence", "cfel-ledger.jsonl")
}

// Append, CFEL Record'unu degistirilemez hash zincirine ekler.
// Her yeni kayit onceki kaydin hash'ini (previous_hash) icerir;
// zincir bozulursa Load/Verify hata verir.
// Dondurdugu int, yeni kaydin ledger icindeki indexidir.
func Append(r Record) (auditlog.Entry, int, string, error) {
	path := LedgerPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return auditlog.Entry{}, -1, "", fmt.Errorf("cfel ledger dir: %w", err)
	}

	log := auditlog.New(path)
	entry, err := log.Append(
		r.EvidenceID,
		"CFEL_LOCK",
		"mios-settlement",
		r.Truth,
		r.Slot,
		r.RecordHash,
		"LOCKED",
	)
	if err != nil {
		return auditlog.Entry{}, -1, path, fmt.Errorf("cfel append: %w", err)
	}

	index := len(log.Entries()) - 1
	if index < 0 {
		index = 0
	}

	return entry, index, path, nil
}
