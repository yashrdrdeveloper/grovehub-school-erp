package ratelimit

import (
	"net"
	"strings"
	"sync"
	"time"
)

type entry struct {
	started time.Time
	count   int
}

type Limiter struct {
	mu        sync.Mutex
	entries   map[string]entry
	capacity  int
	window    time.Duration
	now       func() time.Time
	lastSweep time.Time
}

func New(capacity int, window time.Duration, now func() time.Time) *Limiter {
	if capacity < 1 {
		capacity = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	if now == nil {
		now = time.Now
	}
	return &Limiter{entries: make(map[string]entry), capacity: capacity, window: window, now: now}
}

func (l *Limiter) Allow(key string, limit int) (bool, time.Duration) {
	if limit < 1 {
		return true, 0
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	value, exists := l.entries[key]
	if !exists || !now.Before(value.started.Add(l.window)) {
		if exists {
			delete(l.entries, key)
		}
		if len(l.entries) >= l.capacity || !now.Before(l.lastSweep.Add(l.window/4)) {
			for candidate, current := range l.entries {
				if !now.Before(current.started.Add(l.window)) {
					delete(l.entries, candidate)
				}
			}
			l.lastSweep = now
		}
		if !exists && len(l.entries) >= l.capacity {
			remaining := l.window
			for _, active := range l.entries {
				until := active.started.Add(l.window).Sub(now)
				if until > 0 && until < remaining {
					remaining = until
				}
			}
			return false, remaining
		}
		value = entry{started: now}
	}
	if value.count >= limit {
		remaining := value.started.Add(l.window).Sub(now)
		if remaining < 0 {
			remaining = 0
		}
		return false, remaining
	}
	value.count++
	l.entries[key] = value
	return true, 0
}

func (l *Limiter) Size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

func NormalizeRemoteAddress(address string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(address))
	if err != nil {
		host = strings.TrimSpace(address)
	}
	if ip := net.ParseIP(strings.Trim(host, "[]")); ip != nil {
		return ip.String()
	}
	if host == "" {
		return "unknown"
	}
	return strings.ToLower(host)
}
