package middlewares

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/aunefyren/wrapperr/files"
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

// basicAuthEnabled reports whether an HTTP Basic header would be checked at all.
// When it would not, the request is refused before any password check.
var basicAuthEnabled = func() bool {
	config, err := files.GetConfig()
	if err != nil || !config.BasicAuth {
		return false
	}
	_, mfaActive, err := files.GetAdminState()
	return err == nil && !mfaActive
}

// AdminAuthRateLimit limits failed admin authentication per client. It covers
// the admin login route, and requests carrying an HTTP Basic header while Basic
// auth is enabled. A 401 response counts as a failure, except a bare Basic
// challenge (no credentials were sent). Once the limit is hit, further attempts
// get 429 until the window ends. A successful admin login clears the count.
//
// Register it only on routes that check credentials. Browsers send saved Basic
// credentials to every route under /api/, so on other routes (such as the
// parallel poster loads) it would only use up reservations and return 429.
//
// The client is the TCP peer address, not ClientIP(): the router trusts every
// proxy, so X-Forwarded-For would let a caller pick a fresh key per request.
// Behind a reverse proxy, all clients therefore share the proxy's limit.
func AdminAuthRateLimit() gin.HandlerFunc {
	return func(context *gin.Context) {
		isLogin := strings.HasSuffix(context.FullPath(), "/login/admin")
		isBasic := strings.HasPrefix(strings.ToLower(context.GetHeader("Authorization")), "basic")
		if !isLogin && !(isBasic && basicAuthEnabled()) {
			context.Next()
			return
		}

		ip := context.RemoteIP()
		if !adminAuthLimiter.attempt(ip, time.Now()) {
			context.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many failed login attempts. Try again later."})
			context.Abort()
			return
		}

		context.Next()

		status := context.Writer.Status()
		switch {
		case status == http.StatusUnauthorized && context.Writer.Header().Get("WWW-Authenticate") == "":
			// A failed attempt: keep the reservation.
		case status == http.StatusOK && isLogin:
			adminAuthLimiter.reset(ip)
		default:
			adminAuthLimiter.release(ip)
		}
	}
}
