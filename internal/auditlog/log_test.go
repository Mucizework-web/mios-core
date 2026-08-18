package auditlog

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

func tempLog(t *testing.T) *Log {
	t.Helper()
	d := t.TempDir()
	return New(filepath.Join(d, "audit.jsonl"))
}

func TestAuditLogAppendAndVerify(t *testing.T) {
	l := tempLog(t)
	_, err := l.Append("evt-1", "P0", "EAAC", "sig1", 100, "payload1", "PASS")
	if err != nil {
		t.Fatalf("append: %v", err)
	}
	_, err = l.Append("evt-2", "P1", "EAAC", "sig2", 200, "payload2", "PASS")
	if err != nil {
		t.Fatalf("append2: %v", err)
	}
	if err := l.Verify(); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if len(l.Entries()) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(l.Entries()))
	}
}

func TestAuditLogDuplicate(t *testing.T) {
	l := tempLog(t)
	if _, err := l.Append("evt-1", "P0", "EAAC", "sig1", 100, "payload1", "PASS"); err != nil {
		t.Fatalf("append: %v", err)
	}
	if _, err := l.Append("evt-1", "P0", "EAAC", "sig1", 100, "payload1", "PASS"); err == nil {
		t.Fatalf("expected duplicate error")
	}
}

func TestAuditLogRestart(t *testing.T) {
	d := t.TempDir()
	path := filepath.Join(d, "audit.jsonl")
	l1 := New(path)
	_, _ = l1.Append("evt-1", "P0", "EAAC", "sig1", 100, "payload1", "PASS")
	l2 := New(path)
	if err := l2.Verify(); err != nil {
		t.Fatalf("restart verify: %v", err)
	}
	if len(l2.Entries()) != 1 {
		t.Fatalf("expected 1 entry after restart, got %d", len(l2.Entries()))
	}
}

func TestAuditLogConcurrency(t *testing.T) {
	l := tempLog(t)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _ = l.Append(fmtID(i), "P", "A", "s", uint64(i), "p", "PASS")
		}(i)
	}
	wg.Wait()
	if err := l.Verify(); err != nil {
		t.Fatalf("concurrency verify: %v", err)
	}
	if len(l.Entries()) != 50 {
		t.Fatalf("expected 50 entries, got %d", len(l.Entries()))
	}
}

func TestAuditLogReplay(t *testing.T) {
	l := tempLog(t)
	_, _ = l.Append("evt-1", "P0", "EAAC", "sig1", 100, "payload1", "PASS")
	_, _ = l.Append("evt-2", "P1", "EAAC", "sig2", 200, "payload2", "PASS")
	l2 := New(l.Path())
	if err := l2.Verify(); err != nil {
		t.Fatalf("replay verify: %v", err)
	}
}

func fmtID(i int) string {
	return fmt.Sprintf("evt-%04d", i)
}
