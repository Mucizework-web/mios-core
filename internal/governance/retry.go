package governance

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// RetryPolicy, decorrelated jitter ile RPC çağrıları için yeniden deneme
// stratejisini tanımlar.
type RetryPolicy struct {
	BaseDelayMs int
	MaxDelayMs  int
	Factor      float64
	MaxRetries  int
}

// DefaultRetryPolicy, belirtilen sabit değerlerle öntanımlı politikadır.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		BaseDelayMs: 800,
		MaxDelayMs:  12000,
		Factor:      2.0,
		MaxRetries:  8,
	}
}

// Do, verilen işlemi en fazla MaxRetries kez dener. Geçici hatalar
// (rate limit, 429, timeout) için jitter uygular. Bilinmeyen RPC
// hataları UNKNOWN_RPC_ERROR olarak sınıflandırılır.
func (p RetryPolicy) Do(ctx context.Context, op func() error) error {
	delay := time.Duration(p.BaseDelayMs) * time.Millisecond

	for attempt := 0; attempt <= p.MaxRetries; attempt++ {
		err := op()
		if err == nil {
			return nil
		}

		if !isTransientError(err) {
			return fmt.Errorf("UNKNOWN_RPC_ERROR: %w", err)
		}

		if attempt == p.MaxRetries {
			return fmt.Errorf("retry exhausted: %w", err)
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout: %w", ctx.Err())
		case <-time.After(jitterDelay(delay, p.MaxDelayMs)):
		}

		delay = time.Duration(float64(delay) * p.Factor)
		if int(delay.Milliseconds()) > p.MaxDelayMs {
			delay = time.Duration(p.MaxDelayMs) * time.Millisecond
		}
	}

	return errors.New("retry loop ended without success")
}

func isTransientError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "too many requests") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "temporary")
}

func jitterDelay(current time.Duration, maxMs int) time.Duration {
	max := time.Duration(maxMs) * time.Millisecond
	if current > max {
		current = max
	}
	// Decorrelated jitter: yeniden denemeler arası gecikmeyi rastgeleleştirir.
	next := time.Duration(rand.Int63n(int64(current)) + int64(current)/2)
	if next > max {
		next = max
	}
	return next
}
