package middlewares

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aunefyren/wrapperr/modules"
	"github.com/gin-gonic/gin"
)

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(SecurityHeaders())
	router.GET("/", func(context *gin.Context) { context.String(http.StatusOK, "page") })

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	policy := recorder.Header().Get("Content-Security-Policy")
	for _, directive := range []string{"script-src 'self'", "object-src 'none'", "frame-ancestors 'none'", "connect-src 'self' https://plex.tv"} {
		if !strings.Contains(policy, directive) {
			t.Errorf("policy %q lacks %q", policy, directive)
		}
	}
	if strings.Contains(policy, "unsafe-eval") || strings.Contains(strings.Split(strings.Split(policy, "script-src")[1], ";")[0], "unsafe-inline") {
		t.Errorf("script-src is not strict: %q", policy)
	}
	if recorder.Header().Get("X-Content-Type-Options") != "nosniff" || recorder.Header().Get("X-Frame-Options") != "DENY" {
		t.Errorf("missing headers: %v", recorder.Header())
	}
}

func TestContentSecurityPolicyPlexOverride(t *testing.T) {
	t.Cleanup(func() { modules.SetPlexEndpoints("", "") })
	modules.SetPlexEndpoints("http://mock-plex:8080", "http://localhost:18283/some/path")
	if policy := ContentSecurityPolicy(); !strings.Contains(policy, "connect-src 'self' http://localhost:18283;") {
		t.Errorf("override origin missing: %q", policy)
	}
}
