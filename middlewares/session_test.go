package middlewares

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newSessionContext(t *testing.T, header http.Header, cookies ...*http.Cookie) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "http://wrapperr.test/api/get/config", nil)
	for key, values := range header {
		for _, value := range values {
			context.Request.Header.Add(key, value)
		}
	}
	for _, cookie := range cookies {
		context.Request.AddCookie(cookie)
	}
	return context, recorder
}

func TestSetSessionCookieAttributes(t *testing.T) {
	context, recorder := newSessionContext(t, nil)
	SetSessionCookie(context, AdminSession, "header.claims.signature")

	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != "wrapperr-admin" || cookie.Value != "header.claims.signature" {
		t.Errorf("cookie %s=%s", cookie.Name, cookie.Value)
	}
	if !cookie.HttpOnly {
		t.Error("cookie is not HttpOnly")
	}
	if cookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("SameSite = %v, want Strict", cookie.SameSite)
	}
	if cookie.Path != "/" || cookie.MaxAge <= 0 {
		t.Errorf("Path = %q, MaxAge = %d", cookie.Path, cookie.MaxAge)
	}
	if cookie.Secure {
		t.Error("cookie is Secure on a plain HTTP request")
	}

	context, recorder = newSessionContext(t, nil)
	context.Request.TLS = &tls.ConnectionState{}
	SetSessionCookie(context, UserSession, "token")
	if cookie := recorder.Result().Cookies()[0]; cookie.Name != "wrapperr-user" || !cookie.Secure {
		t.Errorf("HTTPS cookie: name %q, Secure %t", cookie.Name, cookie.Secure)
	}
}

func TestClearSessionCookie(t *testing.T) {
	context, recorder := newSessionContext(t, nil)
	ClearSessionCookie(context, UserSession)
	cookie := recorder.Result().Cookies()[0]
	if cookie.Name != "wrapperr-user" || cookie.MaxAge >= 0 {
		t.Errorf("cookie %s MaxAge %d, want a deletion", cookie.Name, cookie.MaxAge)
	}
}

func TestSessionAuthorization(t *testing.T) {
	adminCookie := &http.Cookie{Name: "wrapperr-admin", Value: "admin.jwt"}
	userCookie := &http.Cookie{Name: "wrapperr-user", Value: "user.jwt"}
	legacyCookie := &http.Cookie{Name: "wrapperr-admin", Value: "Bearer%20legacy.jwt"}

	tests := []struct {
		name    string
		kind    SessionKind
		header  http.Header
		cookies []*http.Cookie
		want    string
	}{
		{"nothing", AdminSession, nil, nil, ""},
		{"bearer header wins", AdminSession, http.Header{"Authorization": {"Bearer header.jwt"}}, []*http.Cookie{adminCookie}, "Bearer header.jwt"},
		{"admin cookie", AdminSession, nil, []*http.Cookie{adminCookie, userCookie}, "Bearer admin.jwt"},
		{"user cookie", UserSession, nil, []*http.Cookie{adminCookie, userCookie}, "Bearer user.jwt"},
		{"other kind only", UserSession, nil, []*http.Cookie{adminCookie}, ""},
		{"legacy cookie value", AdminSession, nil, []*http.Cookie{legacyCookie}, "Bearer legacy.jwt"},
		{"basic header falls back to cookie", AdminSession, http.Header{"Authorization": {"Basic Zm9vOmJhcg=="}}, []*http.Cookie{adminCookie}, "Bearer admin.jwt"},
		{"basic header alone", AdminSession, http.Header{"Authorization": {"Basic Zm9vOmJhcg=="}}, nil, ""},
		{"same-origin fetch", AdminSession, http.Header{"Sec-Fetch-Site": {"same-origin"}}, []*http.Cookie{adminCookie}, "Bearer admin.jwt"},
		{"cross-site fetch", AdminSession, http.Header{"Sec-Fetch-Site": {"cross-site"}}, []*http.Cookie{adminCookie}, ""},
		{"same-site fetch", AdminSession, http.Header{"Sec-Fetch-Site": {"same-site"}}, []*http.Cookie{adminCookie}, ""},
		{"matching origin", AdminSession, http.Header{"Origin": {"http://wrapperr.test"}}, []*http.Cookie{adminCookie}, "Bearer admin.jwt"},
		{"foreign origin", AdminSession, http.Header{"Origin": {"https://evil.test"}}, []*http.Cookie{adminCookie}, ""},
		{"null origin", AdminSession, http.Header{"Origin": {"null"}}, []*http.Cookie{adminCookie}, ""},
		{"cross-site bearer header", AdminSession, http.Header{"Authorization": {"Bearer header.jwt"}, "Sec-Fetch-Site": {"cross-site"}}, nil, "Bearer header.jwt"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := newSessionContext(t, test.header, test.cookies...)
			if got := SessionAuthorization(context, test.kind); got != test.want {
				t.Errorf("SessionAuthorization = %q, want %q", got, test.want)
			}
		})
	}
}

func TestRefreshSessionCookieOnlyForCookieSessions(t *testing.T) {
	context, recorder := newSessionContext(t, http.Header{"Authorization": {"Bearer header.jwt"}})
	SessionAuthorization(context, AdminSession)
	RefreshSessionCookie(context, AdminSession)
	if len(recorder.Result().Cookies()) != 0 {
		t.Error("a header session got a cookie")
	}

	context, recorder = newSessionContext(t, nil, &http.Cookie{Name: "wrapperr-admin", Value: "Bearer%20legacy.jwt"})
	SessionAuthorization(context, AdminSession)
	RefreshSessionCookie(context, AdminSession)
	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "legacy.jwt" || !cookies[0].HttpOnly {
		t.Errorf("legacy cookie not re-issued as HttpOnly: %+v", cookies)
	}
}

// Login, logout and admin creation take no session, so SameSite does not
// protect them; they refuse cross-site browser requests themselves.
func TestSameOriginOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/login/plex-auth", SameOriginOnly(), func(context *gin.Context) {
		context.Status(http.StatusOK)
	})

	cases := []struct {
		name   string
		header map[string]string
		want   int
	}{
		{"api client without browser headers", nil, http.StatusOK},
		{"same-origin fetch", map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusOK},
		{"cross-site form", map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		{"same-site subdomain", map[string]string{"Sec-Fetch-Site": "same-site"}, http.StatusForbidden},
		{"older browser, own origin", map[string]string{"Origin": "http://wrapperr.test"}, http.StatusOK},
		{"older browser, foreign origin", map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
	}
	for _, tc := range cases {
		request := httptest.NewRequest(http.MethodPost, "http://wrapperr.test/api/login/plex-auth", nil)
		for key, value := range tc.header {
			request.Header.Set(key, value)
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, recorder.Code, tc.want)
		}
	}
}
