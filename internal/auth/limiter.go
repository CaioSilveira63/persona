package auth

import (
	"net/netip"
	"sync"
	"time"
)

const (
	maxPerSource = 5
	maxGlobal    = 40
	window       = 15 * time.Minute
	maxTracked   = 4096
	maxTrusted   = 16
)

type bucket struct {
	count       int
	start, lock time.Time
	strikes     int
}

// Limiter locks out repeated login failures per source and globally.
type Limiter struct {
	mu      sync.Mutex
	sources map[string]*bucket
	global  bucket
	// trusted sources logged in before; the global lock does not apply to them.
	trusted map[string]time.Time
	Now     func() time.Time
}

// NewLimiter returns an empty limiter.
func NewLimiter() *Limiter {
	return &Limiter{sources: map[string]*bucket{}, trusted: map[string]time.Time{}, Now: time.Now}
}

// sourceKey groups IPv6 addresses by /64.
func sourceKey(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	if a.Is6() && !a.Is4In6() {
		p, _ := a.Prefix(64)
		return p.String()
	}
	return a.String()
}

// Attempt reserves one attempt, counting it as a failure until Success says
// otherwise, so parallel guesses cannot slip past the limit.
func (l *Limiter) Attempt(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.Now()
	key := sourceKey(ip)
	_, known := l.trusted[key]
	if !known && now.Before(l.global.lock) {
		return false
	}
	b := l.sources[key]
	if b == nil {
		if len(l.sources) >= maxTracked {
			l.evict()
		}
		b = &bucket{start: now}
		l.sources[key] = b
	}
	if now.Before(b.lock) {
		return false
	}
	if now.Sub(b.start) > window {
		b.count, b.start = 0, now
	}
	b.count++
	if b.count >= maxPerSource {
		b.lock = now.Add(window << min(b.strikes, 6))
		b.strikes++
		b.count = 0
	}
	if known {
		return true
	}
	if now.Sub(l.global.start) > window {
		l.global.count, l.global.start = 0, now
	}
	l.global.count++
	if l.global.count >= maxGlobal {
		l.global.lock = now.Add(window)
		l.global.count = 0
	}
	return true
}

// evict drops the oldest unlocked source, so a flood cannot shut out new ones.
func (l *Limiter) evict() {
	now, oldest, victim := l.Now(), time.Time{}, ""
	for k, v := range l.sources {
		if now.After(v.lock) && (victim == "" || v.start.Before(oldest)) {
			victim, oldest = k, v.start
		}
	}
	if victim == "" {
		for k := range l.sources {
			victim = k
			break
		}
	}
	delete(l.sources, victim)
}

// Success clears the failures of ip and returns its global slot.
func (l *Limiter) Success(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := sourceKey(ip)
	delete(l.sources, key)
	_, known := l.trusted[key]
	if len(l.trusted) >= maxTrusted && !known {
		clear(l.trusted)
	}
	l.trusted[key] = l.Now()
	if !known && l.global.count > 0 {
		l.global.count--
	}
}
