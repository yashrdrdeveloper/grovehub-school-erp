package gateway_test

import (
	"sync"
	"testing"
	"time"

	"grovehub/libs/platform/gateway/internal/src/middleware/ratelimit"
)

func TestNormalizeRemoteAddress(t *testing.T) {
	for _, test := range []struct{ input, want string }{
		{"192.0.2.1:40001", "192.0.2.1"},
		{"[2001:db8::1]:40001", "2001:db8::1"},
		{"192.0.2.1", "192.0.2.1"},
		{"", "unknown"},
	} {
		if got := ratelimit.NormalizeRemoteAddress(test.input); got != test.want {
			t.Errorf("NormalizeRemoteAddress(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestLimiterExpiresEntriesAndBoundsMemory(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := ratelimit.New(1, time.Minute, func() time.Time { return now })
	if allowed, _ := limiter.Allow("first", 1); !allowed {
		t.Fatal("first request was denied")
	}
	if allowed, retry := limiter.Allow("first", 1); allowed || retry != time.Minute {
		t.Fatalf("over-limit request allowed/retry = %v/%s", allowed, retry)
	}
	if allowed, _ := limiter.Allow("second", 1); allowed {
		t.Fatal("new key bypassed bounded capacity")
	}
	if limiter.Size() != 1 {
		t.Fatalf("entries=%d, want capacity 1", limiter.Size())
	}
	now = now.Add(time.Minute)
	if allowed, _ := limiter.Allow("second", 1); !allowed {
		t.Fatal("expired entry was not reclaimed")
	}
	if limiter.Size() != 1 {
		t.Fatalf("entries after expiry=%d, want 1", limiter.Size())
	}
}

func TestLimiterIsConcurrencySafe(t *testing.T) {
	limiter := ratelimit.New(10, time.Minute, time.Now)
	var wait sync.WaitGroup
	allowed := 0
	var mu sync.Mutex
	for index := 0; index < 100; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if ok, _ := limiter.Allow("single", 25); ok {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wait.Wait()
	if allowed != 25 {
		t.Fatalf("allowed requests=%d, want 25", allowed)
	}
}
