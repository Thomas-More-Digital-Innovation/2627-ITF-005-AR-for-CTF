package api

import (
	"sync"
	"time"
)

// Limiter decides whether a device may make another answer attempt.
type Limiter interface {
	Allow(deviceID string) (retryAfter time.Duration, ok bool)
}

// WindowLimiter is a sliding-window limiter kept in memory, so its state is
// lost on restart and is only correct for a single API instance.
type WindowLimiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	now       func() time.Time
	hits      map[string][]time.Time
	lastSweep time.Time
}

// NewWindowLimiter allows limit attempts per window for each device ID. The
// clock is injected so tests do not sleep.
func NewWindowLimiter(limit int, window time.Duration, now func() time.Time) *WindowLimiter {
	return &WindowLimiter{limit: limit, window: window, now: now, hits: map[string][]time.Time{}, lastSweep: now()}
}

// Allow records an attempt unless the device is over the limit. When it is,
// retryAfter is the time until its oldest attempt leaves the window.
func (l *WindowLimiter) Allow(deviceID string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	recent := l.recent(deviceID, now)
	if len(recent) >= l.limit {
		return recent[0].Add(l.window).Sub(now), false
	}
	l.hits[deviceID] = append(recent, now)
	return 0, true
}

// recent returns the attempts of one device still inside the window.
func (l *WindowLimiter) recent(deviceID string, now time.Time) []time.Time {
	cutoff := now.Add(-l.window)
	hits := l.hits[deviceID]
	for len(hits) > 0 && !hits[0].After(cutoff) {
		hits = hits[1:]
	}
	return hits
}

// sweep deletes devices with no attempt in the window, at most once a window.
// shortcut: a flood of fake device IDs grows the map for one window, upgrade
// to a key cap if the API is ever exposed beyond the venue.
func (l *WindowLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < l.window {
		return
	}
	l.lastSweep = now
	for id := range l.hits {
		if len(l.recent(id, now)) == 0 {
			delete(l.hits, id)
		}
	}
}
