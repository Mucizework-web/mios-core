package governance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRetrySuccessFirstAttempt(t *testing.T) {
	p := DefaultRetryPolicy()
	ctx := context.Background()
	calls := 0
	err := p.Do(ctx, func() error {
		calls++
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

func TestRetryExhaustion(t *testing.T) {
	p := RetryPolicy{BaseDelayMs: 10, MaxDelayMs: 100, Factor: 1.5, MaxRetries: 3}
	ctx := context.Background()
	calls := 0
	err := p.Do(ctx, func() error {
		calls++
		return fmt.Errorf("429 too many requests")
	})
	if err == nil {
		t.Fatal("expected retry exhaustion")
	}
	if !strings.Contains(err.Error(), "retry exhausted") {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 4 {
		t.Fatalf("expected 4 calls, got %d", calls)
	}
}

func TestRetryUnknownRPCError(t *testing.T) {
	p := DefaultRetryPolicy()
	ctx := context.Background()
	err := p.Do(ctx, func() error {
		return errors.New("permanent failure")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "UNKNOWN_RPC_ERROR") {
		t.Fatalf("expected UNKNOWN_RPC_ERROR, got %v", err)
	}
}

func TestRetryTimeout(t *testing.T) {
	p := RetryPolicy{BaseDelayMs: 100, MaxDelayMs: 500, Factor: 2.0, MaxRetries: 10}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := p.Do(ctx, func() error {
		return fmt.Errorf("timeout")
	})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("expected timeout, got %v", err)
	}
}

func TestJitterDelayWithinMax(t *testing.T) {
	d := jitterDelay(100*time.Millisecond, 200)
	if d > 200*time.Millisecond || d <= 0 {
		t.Fatalf("unexpected jitter: %v", d)
	}
}
