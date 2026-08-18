package auditlog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Entry struct {
	EventID      string    `json:"event_id"`
	Timestamp    time.Time `json:"timestamp"`
	PreviousHash string    `json:"previous_hash"`
	CurrentHash  string    `json:"current_hash"`
	EventType    string    `json:"event_type"`
	Actor        string    `json:"actor"`
	Signature    string    `json:"signature"`
	Slot         uint64    `json:"slot"`
	PayloadHash  string    `json:"payload_hash"`
	Status       string    `json:"status"`
}

type Log struct {
	mu      sync.Mutex
	entries []Entry
	seen    map[string]bool
	path    string
}

func New(path string) *Log {
	if path == "" {
		path = filepath.Join(os.TempDir(), "mios-audit-log.jsonl")
	}
	l := &Log{path: path, seen: map[string]bool{}}
	_ = l.Load()
	return l
}

func (l *Log) hash(e Entry) string {
	raw, _ := json.Marshal(struct {
		PreviousHash string `json:"previous_hash"`
		EventID      string `json:"event_id"`
		Timestamp    int64  `json:"timestamp"`
		EventType    string `json:"event_type"`
		Actor        string `json:"actor"`
		Signature    string `json:"signature"`
		Slot         uint64 `json:"slot"`
		PayloadHash  string `json:"payload_hash"`
		Status       string `json:"status"`
	}{
		PreviousHash: e.PreviousHash,
		EventID:      e.EventID,
		Timestamp:    e.Timestamp.UnixNano(),
		EventType:    e.EventType,
		Actor:        e.Actor,
		Signature:    e.Signature,
		Slot:         e.Slot,
		PayloadHash:  e.PayloadHash,
		Status:       e.Status,
	})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (l *Log) Append(eventID, eventType, actor, signature string, slot uint64, payloadHash, status string) (Entry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.seen[eventID] {
		return Entry{}, errors.New("duplicate event")
	}

	prev := ""
	if len(l.entries) > 0 {
		prev = l.entries[len(l.entries)-1].CurrentHash
	}

	e := Entry{
		EventID:      eventID,
		Timestamp:    time.Now().UTC(),
		PreviousHash: prev,
		EventType:    eventType,
		Actor:        actor,
		Signature:    signature,
		Slot:         slot,
		PayloadHash:  payloadHash,
		Status:       status,
	}
	e.CurrentHash = l.hash(e)
	l.entries = append(l.entries, e)
	l.seen[eventID] = true
	_ = l.persist()
	return e, nil
}

func (l *Log) persist() error {
	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if len(l.entries) == 0 {
		return nil
	}
	last := l.entries[len(l.entries)-1]
	raw, _ := json.Marshal(last)
	_, err = fmt.Fprintln(f, string(raw))
	return err
}

func (l *Log) Load() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	data, err := os.ReadFile(l.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	l.entries = nil
	l.seen = map[string]bool{}
	prev := ""
	for line := range splitLines(string(data)) {
		var e Entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return err
		}
		if e.PreviousHash != prev {
			return fmt.Errorf("chain broken: expected previous %s got %s at %s", prev, e.PreviousHash, e.EventID)
		}
		expected := l.hash(e)
		if e.CurrentHash != expected {
			return fmt.Errorf("hash mismatch at %s", e.EventID)
		}
		l.entries = append(l.entries, e)
		l.seen[e.EventID] = true
		prev = e.CurrentHash
	}
	return nil
}

func (l *Log) Verify() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) == 0 {
		return nil
	}
	prev := ""
	for _, e := range l.entries {
		if e.PreviousHash != prev {
			return fmt.Errorf("chain broken at %s", e.EventID)
		}
		if e.CurrentHash != l.hash(e) {
			return fmt.Errorf("hash mismatch at %s", e.EventID)
		}
		prev = e.CurrentHash
	}
	return nil
}

func (l *Log) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Entry, len(l.entries))
	copy(out, l.entries)
	return out
}

func splitLines(s string) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		start := 0
		for i := 0; i < len(s); i++ {
			if s[i] == '\n' {
				line := s[start:i]
				if len(line) > 0 {
					ch <- line
				}
				start = i + 1
			}
		}
		if start < len(s) {
			ch <- s[start:]
		}
	}()
	return ch
}

func (l *Log) Path() string { return l.path }

func (l *Log) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = nil
	l.seen = map[string]bool{}
	_ = os.Remove(l.path)
}

func (l *Log) Stats() map[string]int {
	l.mu.Lock()
	defer l.mu.Unlock()
	m := map[string]int{}
	for _, e := range l.entries {
		m[e.EventType]++
	}
	return m
}

func SortedStats(m map[string]int) [][2]string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([][2]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, [2]string{k, fmt.Sprintf("%d", m[k])})
	}
	return out
}
