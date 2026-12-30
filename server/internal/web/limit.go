package web

import (
	"sync"
	"time"
)

const most = 50_000 // addresses remembered at once

// Limit lets n requests through in every window. It lives in memory: the server is one.
type Limit struct {
	mu     sync.Mutex
	window time.Duration
	since  time.Time
	seen   map[string]int
}

func NewLimit(window time.Duration) *Limit { return &Limit{window: window, seen: map[string]int{}} }

// Take says how many requests are left and when the count begins anew. left is -1 if there are none.
func (l *Limit) Take(who string, n int, now time.Time) (left int, again time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.since) >= l.window {
		l.since = now
		clear(l.seen)
	}
	again = l.window - now.Sub(l.since)
	used, known := l.seen[who]
	if used >= n || !known && len(l.seen) >= most {
		return -1, again
	}
	l.seen[who] = used + 1
	return n - used - 1, again
}
