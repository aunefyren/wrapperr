package middlewares

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// newLimitRouter mirrors the real layout: the limiter on a login route and an
// admin route whose result is chosen by the test, plus an unlimited poster
// route that holds each request until hold is closed (nil: no hold).
func newLimitRouter(t *testing.T) *gin.Engine {
	t.Helper()
	return newLimitRouterHolding(t, nil, nil)
}

func newLimitRouterHolding(t *testing.T, hold chan struct{}, entered *int32) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	adminAuthLimiter = &authLimiter{failures: map[string]*authFailures{}}
	original := basicAuthEnabled
	basicAuthEnabled = func() bool { return true }
	t.Cleanup(func() { basicAuthEnabled = original })

	router := gin.New()
	api := router.Group("/api")
	limit := AdminAuthRateLimit()
	api.GET("/get/poster/:serverHash/:filename", func(context *gin.Context) {
		if hold != nil {
			atomic.AddInt32(entered, 1)
			<-hold
		}
		context.Status(http.StatusOK)
	})
	api.POST("/login/admin", limit, func(context *gin.Context) {
		switch context.Query("result") {
		case "ok":
			context.JSON(http.StatusOK, gin.H{})
		case "challenge":
			context.Writer.Header().Add("WWW-Authenticate", `Basic realm="test"`)
			context.JSON(http.StatusUnauthorized, gin.H{})
		default:
			context.JSON(http.StatusUnauthorized, gin.H{})
		}
	})
	api.POST("/get/config", limit, func(context *gin.Context) {
		context.JSON(http.StatusUnauthorized, gin.H{})
	})
	return router
}

func send(router *gin.Engine, path, ip, authorization string) int {
	request := httptest.NewRequest(http.MethodPost, path, nil)
	request.RemoteAddr = ip + ":40000"
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder.Code
}

func TestAdminAuthRateLimitLogin(t *testing.T) {
	router := newLimitRouter(t)

	for i := 0; i < adminAuthMaxFailures; i++ {
		if code := send(router, "/api/login/admin", "192.0.2.1", ""); code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: got %d, want 401", i+1, code)
		}
	}
	if code := send(router, "/api/login/admin?result=ok", "192.0.2.1", ""); code != http.StatusTooManyRequests {
		t.Fatalf("after %d failures: got %d, want 429", adminAuthMaxFailures, code)
	}
	if code := send(router, "/api/login/admin?result=ok", "192.0.2.2", ""); code != http.StatusOK {
		t.Fatalf("another client was blocked: got %d", code)
	}
}

func TestAdminAuthRateLimitBasicHeader(t *testing.T) {
	router := newLimitRouter(t)
	basic := basicHeader("fakeadmin:wrong-pass")

	for i := 0; i < adminAuthMaxFailures; i++ {
		send(router, "/api/get/config", "192.0.2.3", basic)
	}
	if code := send(router, "/api/get/config", "192.0.2.3", basic); code != http.StatusTooManyRequests {
		t.Fatalf("Basic guessing not limited: got %d, want 429", code)
	}
	if code := send(router, "/api/login/admin?result=ok", "192.0.2.3", ""); code != http.StatusTooManyRequests {
		t.Fatalf("login not blocked for the same client: got %d, want 429", code)
	}
}

func TestAdminAuthRateLimitIgnores(t *testing.T) {
	router := newLimitRouter(t)

	for i := 0; i < adminAuthMaxFailures*2; i++ {
		// Expired bearer sessions are not password guesses.
		send(router, "/api/get/config", "192.0.2.4", "Bearer expired")
		// The bare Basic challenge carries no credentials.
		send(router, "/api/login/admin?result=challenge", "192.0.2.4", "")
	}
	if code := send(router, "/api/login/admin?result=ok", "192.0.2.4", ""); code != http.StatusOK {
		t.Fatalf("got %d, want 200", code)
	}
}

func TestAdminAuthRateLimitSkipsUnlimitedRoutes(t *testing.T) {
	// Browsers attach saved Basic credentials to every /api request, such as the
	// parallel poster loads. Routes without the limiter must not reserve
	// attempts, or the posters get 429 and the admin's allowance is used up.
	hold := make(chan struct{})
	var entered int32
	router := newLimitRouterHolding(t, hold, &entered)
	basic := basicHeader("fakeadmin:fake-pass-123")
	parallel := adminAuthMaxFailures * 2

	codes := make(chan int, parallel)
	var wg sync.WaitGroup
	for i := 0; i < parallel; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			request := httptest.NewRequest(http.MethodGet, "/api/get/poster/hash/1.jpg", nil)
			request.RemoteAddr = "192.0.2.10:40000"
			request.Header.Set("Authorization", basic)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)
			codes <- recorder.Code
		}()
	}
	// Keep every request in flight at once before letting them finish.
	deadline := time.Now().Add(5 * time.Second)
	for atomic.LoadInt32(&entered) < int32(parallel) && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	close(hold)
	wg.Wait()
	close(codes)
	for code := range codes {
		if code != http.StatusOK {
			t.Fatalf("poster request got %d, want 200", code)
		}
	}

	if code := send(router, "/api/login/admin?result=ok", "192.0.2.10", ""); code != http.StatusOK {
		t.Fatalf("login after poster loads: got %d, want 200", code)
	}
}

func TestAdminAuthRateLimitBasicDisabled(t *testing.T) {
	router := newLimitRouter(t)
	basicAuthEnabled = func() bool { return false }

	// With Basic off the header is refused before any password check, so it is
	// not a guess and must not lock the client out.
	for i := 0; i < adminAuthMaxFailures*2; i++ {
		send(router, "/api/get/config", "192.0.2.7", basicHeader("fakeadmin:wrong-pass"))
	}
	if code := send(router, "/api/login/admin?result=ok", "192.0.2.7", ""); code != http.StatusOK {
		t.Fatalf("got %d, want 200", code)
	}
}

func TestAdminAuthRateLimitIgnoresForwardedFor(t *testing.T) {
	router := newLimitRouter(t)

	for i := 0; i < adminAuthMaxFailures; i++ {
		request := httptest.NewRequest(http.MethodPost, "/api/login/admin", nil)
		request.RemoteAddr = "192.0.2.8:40000"
		request.Header.Set("X-Forwarded-For", "10.8.0."+strconv.Itoa(i))
		router.ServeHTTP(httptest.NewRecorder(), request)
	}
	if code := send(router, "/api/login/admin?result=ok", "192.0.2.8", ""); code != http.StatusTooManyRequests {
		t.Fatalf("a rotating X-Forwarded-For escaped the limit: got %d, want 429", code)
	}
}

func TestAdminAuthRateLimitResetAndExpiry(t *testing.T) {
	router := newLimitRouter(t)

	for i := 0; i < adminAuthMaxFailures-1; i++ {
		send(router, "/api/login/admin", "192.0.2.5", "")
	}
	send(router, "/api/login/admin?result=ok", "192.0.2.5", "")
	for i := 0; i < adminAuthMaxFailures-1; i++ {
		send(router, "/api/login/admin", "192.0.2.5", "")
	}
	if code := send(router, "/api/login/admin?result=ok", "192.0.2.5", ""); code != http.StatusOK {
		t.Fatalf("a successful login did not clear the count: got %d", code)
	}

	limiter := &authLimiter{failures: map[string]*authFailures{}}
	start := time.Now()
	for i := 0; i < adminAuthMaxFailures; i++ {
		if !limiter.attempt("192.0.2.6", start) {
			t.Fatalf("attempt %d refused", i+1)
		}
	}
	if limiter.attempt("192.0.2.6", start.Add(time.Minute)) {
		t.Fatal("expected the client to be blocked inside the window")
	}
	if !limiter.attempt("192.0.2.6", start.Add(adminAuthWindow)) {
		t.Fatal("expected the block to end with the window")
	}
}

func TestAdminAuthRateLimitConcurrent(t *testing.T) {
	limiter := &authLimiter{failures: map[string]*authFailures{}}
	now := time.Now()
	var allowed int32
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if limiter.attempt("192.0.2.9", now) {
				atomic.AddInt32(&allowed, 1)
			}
		}()
	}
	wg.Wait()
	if allowed != adminAuthMaxFailures {
		t.Fatalf("%d parallel attempts allowed, want %d", allowed, adminAuthMaxFailures)
	}
}

func TestAdminAuthRateLimitBounded(t *testing.T) {
	limiter := &authLimiter{failures: map[string]*authFailures{}}
	start := time.Now()
	for i := 0; i < adminAuthMaxClients; i++ {
		limiter.attempt("client-"+strconv.Itoa(i), start)
	}
	// A full table of live entries fails closed for new clients.
	if limiter.attempt("new-client", start) {
		t.Fatal("a new client was let through untracked while the table was full")
	}
	if len(limiter.failures) > adminAuthMaxClients {
		t.Fatalf("limiter holds %d clients, cap is %d", len(limiter.failures), adminAuthMaxClients)
	}
	// Once the old entries expire, new clients are tracked again.
	if !limiter.attempt("late-client", start.Add(adminAuthWindow)) {
		t.Fatal("expired entries were not pruned")
	}
}
