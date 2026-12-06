package middlewares

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/utilities"
	"github.com/gin-gonic/gin"
)

// newLimitRouter mirrors the real layout: the limiter on the login route, whose
// result is chosen by the test, and unlimited admin and poster routes. The
// poster route holds each request until hold is closed (nil: no hold).
func newLimitRouter(t *testing.T) *gin.Engine {
	t.Helper()
	return newLimitRouterHolding(t, nil, nil)
}

func newLimitRouterHolding(t *testing.T, hold chan struct{}, entered *int32) *gin.Engine {
	t.Helper()
	return newLimitRouterWithProxies(t, hold, entered, nil)
}

// newLimitRouterWithProxies builds the router with the given trusted proxies,
// as initRouter does from the trusted_proxies setting (nil: trust none).
func newLimitRouterWithProxies(t *testing.T, hold chan struct{}, entered *int32, proxies []string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	adminAuthLimiter = newAuthLimiter()

	router := gin.New()
	if err := router.SetTrustedProxies(proxies); err != nil {
		t.Fatalf("SetTrustedProxies: %v", err)
	}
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
		case "rejected":
			// Wrong Basic credentials: challenged again, but a failure.
			context.Set(utilities.AuthFailedKey, true)
			context.Writer.Header().Add("WWW-Authenticate", `Basic realm="test"`)
			context.JSON(http.StatusUnauthorized, gin.H{})
		default:
			context.JSON(http.StatusUnauthorized, gin.H{})
		}
	})
	api.POST("/get/config", func(context *gin.Context) {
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

func TestAdminAuthRateLimitRejectedBasic(t *testing.T) {
	// Wrong Basic credentials get a new challenge so the browser asks again;
	// they still count as failures.
	router := newLimitRouter(t)
	basic := basicHeader("fakeadmin:wrong-pass")

	for i := 0; i < adminAuthMaxFailures; i++ {
		send(router, "/api/login/admin?result=rejected", "192.0.2.3", basic)
	}
	if code := send(router, "/api/login/admin?result=ok", "192.0.2.3", basic); code != http.StatusTooManyRequests {
		t.Fatalf("Basic guessing not limited: got %d, want 429", code)
	}
}

func TestAdminAuthRateLimitIgnores(t *testing.T) {
	router := newLimitRouter(t)

	for i := 0; i < adminAuthMaxFailures*2; i++ {
		// Admin routes check no password, so they are not limited.
		send(router, "/api/get/config", "192.0.2.4", "Bearer expired")
		send(router, "/api/get/config", "192.0.2.4", basicHeader("fakeadmin:wrong-pass"))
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

func TestAdminAuthRateLimitTrustedProxy(t *testing.T) {
	// Behind a trusted proxy each forwarded client has its own limit, so one
	// client cannot lock out the others.
	router := newLimitRouterWithProxies(t, nil, nil, []string{"192.0.2.8"})

	for i := 0; i < adminAuthMaxFailures; i++ {
		request := httptest.NewRequest(http.MethodPost, "/api/login/admin", nil)
		request.RemoteAddr = "192.0.2.8:40000"
		request.Header.Set("X-Forwarded-For", "198.51.100.1")
		router.ServeHTTP(httptest.NewRecorder(), request)
	}

	check := func(client string, want int) {
		t.Helper()
		request := httptest.NewRequest(http.MethodPost, "/api/login/admin?result=ok", nil)
		request.RemoteAddr = "192.0.2.8:40000"
		request.Header.Set("X-Forwarded-For", client)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("client %s: got %d, want %d", client, recorder.Code, want)
		}
	}
	check("198.51.100.1", http.StatusTooManyRequests)
	check("198.51.100.2", http.StatusOK)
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

	limiter := newAuthLimiter()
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
	limiter := newAuthLimiter()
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
	limiter := newAuthLimiter()
	start := time.Now()
	for i := 0; i < adminAuthMaxClients; i++ {
		limiter.attempt("client-"+strconv.Itoa(i), start.Add(time.Duration(i)*time.Nanosecond))
	}
	// A full table drops its oldest entry instead of refusing new clients,
	// which let anyone with enough addresses lock the admin out.
	if !limiter.attempt("new-client", start.Add(time.Second)) {
		t.Fatal("a new client was refused while the table was full")
	}
	if len(limiter.failures) > adminAuthMaxClients {
		t.Fatalf("limiter holds %d clients, cap is %d", len(limiter.failures), adminAuthMaxClients)
	}
	if _, ok := limiter.failures["client-0"]; ok {
		t.Fatal("the oldest entry was not the one dropped")
	}
	if _, ok := limiter.failures["client-1"]; !ok {
		t.Fatal("a newer entry was dropped")
	}
	if len(limiter.order) > 2*len(limiter.failures)+64 {
		t.Fatalf("queue holds %d items for %d clients", len(limiter.order), len(limiter.failures))
	}
}

// Requests that do not fail must not fill the table.
func TestAdminAuthRateLimitSuccessLeavesNoEntry(t *testing.T) {
	router := newLimitRouter(t)

	for i := 0; i < 50; i++ {
		ip := "192.0.2." + strconv.Itoa(i+10)
		send(router, "/api/login/admin?result=ok", ip, "")
		send(router, "/api/login/admin?result=challenge", ip, "")
	}
	if n := len(adminAuthLimiter.failures); n != 0 {
		t.Fatalf("limiter holds %d entries after requests that did not fail", n)
	}
	if n := len(adminAuthLimiter.order); n > 64 {
		t.Fatalf("queue holds %d items after requests that did not fail", n)
	}
}

// IPv6 clients are counted per /64, so rotating addresses inside one network
// does not give new attempts.
func TestAdminAuthRateLimitGroupsIPv6Networks(t *testing.T) {
	router := newLimitRouter(t)

	for i := 0; i < adminAuthMaxFailures; i++ {
		ip := "[2001:db8:1:2::" + strconv.FormatInt(int64(i+1), 16) + "]"
		if code := send(router, "/api/login/admin", ip, ""); code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: got %d, want 401", i+1, code)
		}
	}
	if code := send(router, "/api/login/admin", "[2001:db8:1:2::ffff]", ""); code != http.StatusTooManyRequests {
		t.Fatalf("another address in the same /64: got %d, want 429", code)
	}
	if code := send(router, "/api/login/admin", "[2001:db8:1:3::1]", ""); code != http.StatusUnauthorized {
		t.Fatalf("an address in another /64: got %d, want 401", code)
	}
	if got := rateLimitKey("192.0.2.1"); got != "192.0.2.1" {
		t.Fatalf("IPv4 key = %q", got)
	}
}
