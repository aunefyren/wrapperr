package middlewares

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/aunefyren/wrapperr/utilities"
	"github.com/gin-gonic/gin"
)

// Failed admin authentication attempts allowed per client within one window.
const (
	adminAuthMaxFailures = 10
	adminAuthWindow      = 15 * time.Minute
	adminAuthMaxClients  = 100000
)

type authFailures struct {
	count int
	start time.Time
}

// queuedClient records when a client's entry was created, oldest first, so
// the oldest entry can be found without scanning the table.
type queuedClient struct {
	key   string
	start time.Time
}

type authLimiter struct {
	mu       sync.Mutex
	failures map[string]*authFailures
	order    []queuedClient
}

func newAuthLimiter() *authLimiter {
	return &authLimiter{failures: map[string]*authFailures{}}
}

var adminAuthLimiter = newAuthLimiter()

// attempt reserves one attempt for key before the credentials are checked, so
// parallel requests cannot all pass the check before any failure is recorded.
// It returns false when key has used up its attempts.
//
// The table is bounded. When it is full, the oldest entry is dropped. It used
// to refuse every new client instead, which let anyone with enough addresses
// lock the admin out.
func (limiter *authLimiter) attempt(key string, now time.Time) bool {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	entry, ok := limiter.failures[key]
	if ok && now.Sub(entry.start) < adminAuthWindow {
		if entry.count >= adminAuthMaxFailures {
			return false
		}
		entry.count++
		return true
	}
	delete(limiter.failures, key)

	for len(limiter.failures) >= adminAuthMaxClients && limiter.evictOldestLocked() {
	}
	limiter.failures[key] = &authFailures{count: 1, start: now}
	limiter.order = append(limiter.order, queuedClient{key: key, start: now})
	return true
}

// evictOldestLocked removes the entry created first and reports whether it
// removed one. Queue items whose entry was removed or replaced since are
// skipped.
func (limiter *authLimiter) evictOldestLocked() bool {
	for len(limiter.order) > 0 {
		oldest := limiter.order[0]
		limiter.order = limiter.order[1:]
		if entry, ok := limiter.failures[oldest.key]; ok && entry.start.Equal(oldest.start) {
			delete(limiter.failures, oldest.key)
			return true
		}
	}
	return false
}

// compactLocked drops stale queue items once they outnumber the live ones, so
// the queue cannot grow without bound.
func (limiter *authLimiter) compactLocked() {
	if len(limiter.order) <= 2*len(limiter.failures)+64 {
		return
	}
	live := make([]queuedClient, 0, len(limiter.failures))
	for _, item := range limiter.order {
		if entry, ok := limiter.failures[item.key]; ok && entry.start.Equal(item.start) {
			live = append(live, item)
		}
	}
	limiter.order = live
}

// release gives back an attempt reserved for a request that did not fail. An
// entry without failures is removed, so requests that do not fail leave
// nothing in the table.
func (limiter *authLimiter) release(key string) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	if entry, ok := limiter.failures[key]; ok {
		entry.count--
		if entry.count <= 0 {
			delete(limiter.failures, key)
			limiter.compactLocked()
		}
	}
}

func (limiter *authLimiter) reset(key string) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	delete(limiter.failures, key)
	limiter.compactLocked()
}

// rateLimitKey is the client a request is counted against: its IP address,
// or for IPv6 its /64 network, since a single host usually controls a whole
// /64 and could otherwise use a new address for every attempt.
func rateLimitKey(clientIP string) string {
	ip := net.ParseIP(clientIP)
	if ip == nil || ip.To4() != nil {
		return clientIP
	}
	network := net.IPNet{IP: ip.Mask(net.CIDRMask(64, 128)), Mask: net.CIDRMask(64, 128)}
	return network.String()
}

// AdminAuthRateLimit limits failed admin password checks per client. Register
// it on every route that checks the admin password: the login (HTTP Basic
// included) and the admin routes that ask for the password again. A 401
// response counts as a failure, except a bare Basic challenge sent before any
// credentials. Once the limit is hit, further attempts get 429 until the
// window ends. A successful request clears the count.
//
// The client is ClientIP(). The router trusts X-Forwarded-For only from the
// proxies in the trusted_proxies setting (none by default), so a caller cannot
// pick a fresh key per request. Without that setting, every client behind a
// reverse proxy shares the proxy's limit.
func AdminAuthRateLimit() gin.HandlerFunc {
	return func(context *gin.Context) {
		key := rateLimitKey(context.ClientIP())
		if !adminAuthLimiter.attempt(key, time.Now()) {
			context.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many failed login attempts. Try again later."})
			context.Abort()
			return
		}

		context.Next()

		status := context.Writer.Status()
		switch {
		case status == http.StatusUnauthorized &&
			(context.Writer.Header().Get("WWW-Authenticate") == "" || context.GetBool(utilities.AuthFailedKey)):
			// A failed attempt: keep the reservation.
		case status == http.StatusOK:
			adminAuthLimiter.reset(key)
		default:
			adminAuthLimiter.release(key)
		}
	}
}
