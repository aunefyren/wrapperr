package middlewares

import (
	"net/http"
	"sync"
	"time"

	"github.com/aunefyren/wrapperr/utilities"
	"github.com/gin-gonic/gin"
)

// Failed admin authentication attempts allowed per client IP within one window.
const (
	adminAuthMaxFailures = 10
	adminAuthWindow      = 15 * time.Minute
	adminAuthMaxClients  = 10000
)

type authFailures struct {
	count int
	start time.Time
}

type authLimiter struct {
	mu       sync.Mutex
	failures map[string]*authFailures
}

var adminAuthLimiter = &authLimiter{failures: map[string]*authFailures{}}

// attempt reserves one attempt for ip before the credentials are checked, so
// parallel requests cannot all pass the check before any failure is recorded.
// It returns false when ip has used up its attempts, or when the table is full
// of live entries (fail closed rather than stop tracking new clients).
func (limiter *authLimiter) attempt(ip string, now time.Time) bool {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	entry, ok := limiter.failures[ip]
	if ok && now.Sub(entry.start) < adminAuthWindow {
		if entry.count >= adminAuthMaxFailures {
			return false
		}
		entry.count++
		return true
	}
	delete(limiter.failures, ip)

	if len(limiter.failures) >= adminAuthMaxClients {
		for key, value := range limiter.failures {
			if now.Sub(value.start) >= adminAuthWindow {
				delete(limiter.failures, key)
			}
		}
		if len(limiter.failures) >= adminAuthMaxClients {
			return false
		}
	}
	limiter.failures[ip] = &authFailures{count: 1, start: now}
	return true
}

// release gives back an attempt reserved for a request that did not fail.
func (limiter *authLimiter) release(ip string) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	if entry, ok := limiter.failures[ip]; ok && entry.count > 0 {
		entry.count--
	}
}

func (limiter *authLimiter) reset(ip string) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	delete(limiter.failures, ip)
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
		ip := context.ClientIP()
		if !adminAuthLimiter.attempt(ip, time.Now()) {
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
			adminAuthLimiter.reset(ip)
		default:
			adminAuthLimiter.release(ip)
		}
	}
}
