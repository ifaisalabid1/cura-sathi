package web

import (
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	sweepInterval = time.Minute

	// Beyond this many visitors, new ones are let through untracked rather
	// than letting memory grow without end. Cloudflare absorbs real floods.
	maxVisitors = 100_000
)

// rateLimiter gives each visitor a bucket of requests that refills over time.
// It lives in memory, which suits a single server, and starts empty after a
// restart.
type rateLimiter struct {
	limit rate.Limit
	burst int

	mu        sync.Mutex
	visitors  map[netip.Prefix]*rate.Limiter
	lastSweep time.Time
}

// newRateLimiter allows each visitor burst requests at once, refilled at limit
// requests a second.
func newRateLimiter(limit rate.Limit, burst int) *rateLimiter {
	return &rateLimiter{
		limit:    limit,
		burst:    burst,
		visitors: make(map[netip.Prefix]*rate.Limiter),
	}
}

// rateLimit rejects requests over l's limit with 429 Too Many Requests.
func (s *server) rateLimit(l *rateLimiter, next http.Handler) http.Handler {
	retryAfter := strconv.Itoa(int(math.Ceil(1 / float64(l.limit))))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(infoFrom(r.Context()).IP) {
			w.Header().Set("Retry-After", retryAfter)
			s.errorPage(w, r, http.StatusTooManyRequests, "Please wait a moment, then try again.")

			return
		}

		next.ServeHTTP(w, r)
	})
}

// allow reports whether the visitor at ip may make another request now.
func (l *rateLimiter) allow(ip netip.Addr) bool {
	key := visitorKey(ip)
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastSweep) > sweepInterval {
		l.sweep(now)
	}

	limiter, ok := l.visitors[key]
	if !ok {
		if len(l.visitors) >= maxVisitors {
			return true
		}

		limiter = rate.NewLimiter(l.limit, l.burst)
		l.visitors[key] = limiter
	}

	return limiter.AllowN(now, 1)
}

// sweep forgets visitors whose bucket has refilled, since a new bucket would
// be the same.
func (l *rateLimiter) sweep(now time.Time) {
	for key, limiter := range l.visitors {
		if limiter.TokensAt(now) >= float64(l.burst) {
			delete(l.visitors, key)
		}
	}

	l.lastSweep = now
}

// visitorKey groups IPv6 addresses by /64, the block a home or server is
// usually given, so a visitor cannot get a fresh bucket by changing the rest.
func visitorKey(ip netip.Addr) netip.Prefix {
	bits := 32
	if ip.Is6() {
		bits = 64
	}

	prefix, _ := ip.Prefix(bits)

	return prefix
}
