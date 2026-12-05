package routes

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/utilities"
	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
)

const (
	testAdminUser     = "fakeadmin"
	testAdminPassword = "fake-pass-123"
	testMFASecret     = "JBSWY3DPEHPK3PXP"
)

// setupAdminLogin points the files package at a temporary config directory
// holding a configured Wrapperr and an admin account, and returns a router
// serving only the admin login route.
func setupAdminLogin(t *testing.T, basicAuth bool, mfaSecret string) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	if err := files.SetConfigDir(t.TempDir()); err != nil {
		t.Fatalf("SetConfigDir: %v", err)
	}
	t.Cleanup(func() { files.SetConfigDir("./config") })

	config := models.WrapperrConfig{
		WrapperrVersion: "{{RELEASE_TAG}}",
		Timezone:        "Europe/Paris",
		WrappedStart:    1,
		WrappedEnd:      2,
		PrivateKey:      "0123456789012345678901234567890123456789",
		BasicAuth:       basicAuth,
		TautulliConfig: []models.TautulliConfig{{
			TautulliApiKey: "fake-api-key",
			TautulliIP:     "10.0.0.1",
			TautulliLength: 5000,
			TautulliPort:   80,
		}},
	}
	if err := files.SaveConfig(config); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	hash, err := utilities.HashAndSalt(testAdminPassword)
	if err != nil {
		t.Fatalf("HashAndSalt: %v", err)
	}
	adminConfig := models.AdminConfig{AdminUsername: testAdminUser, AdminPassword: hash, AdminMFASecret: mfaSecret}
	if err := files.SaveAdminConfig(adminConfig); err != nil {
		t.Fatalf("SaveAdminConfig: %v", err)
	}

	router := gin.New()
	router.POST("/api/login/admin", ApiLogInAdmin)
	return router
}

func postAdminLogin(router *gin.Engine, body string, header http.Header) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/login/admin", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	for key, values := range header {
		for _, value := range values {
			request.Header.Add(key, value)
		}
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func loginBody(username, password, mfaCode string) string {
	body, _ := json.Marshal(models.AdminLoginRequest{AdminUsername: username, AdminPassword: password, AdminMFACode: mfaCode})
	return string(body)
}

func currentMFACode(t *testing.T) string {
	t.Helper()
	code, err := totp.GenerateCode(testMFASecret, time.Now())
	if err != nil {
		t.Fatalf("GenerateCode: %v", err)
	}
	return code
}

func TestApiLogInAdminPassword(t *testing.T) {
	router := setupAdminLogin(t, false, "")

	if recorder := postAdminLogin(router, loginBody(testAdminUser, "wrong-password", ""), nil); recorder.Code != http.StatusUnauthorized {
		t.Errorf("wrong password: status %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if recorder := postAdminLogin(router, loginBody("someone-else", testAdminPassword, ""), nil); recorder.Code != http.StatusUnauthorized {
		t.Errorf("wrong username: status %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	recorder := postAdminLogin(router, loginBody(testAdminUser, testAdminPassword, ""), nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("correct password: status %d, want %d (%s)", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	assertAdminSessionCookie(t, recorder)
}

// assertAdminSessionCookie checks that a login set an HttpOnly session cookie
// and kept the token out of the body, where page scripts could read it.
func assertAdminSessionCookie(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("body: %v", err)
	}
	if _, found := body["data"]; found {
		t.Errorf("login body carries a token: %s", recorder.Body.String())
	}
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == "wrapperr-admin" && cookie.Value != "" {
			if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
				t.Errorf("session cookie HttpOnly=%t SameSite=%v", cookie.HttpOnly, cookie.SameSite)
			}
			return
		}
	}
	t.Error("no wrapperr-admin cookie set")
}

func TestApiLogInAdminMFA(t *testing.T) {
	router := setupAdminLogin(t, false, testMFASecret)

	if recorder := postAdminLogin(router, loginBody(testAdminUser, testAdminPassword, ""), nil); recorder.Code != http.StatusUnauthorized {
		t.Errorf("missing MFA code: status %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if recorder := postAdminLogin(router, loginBody(testAdminUser, testAdminPassword, "000000"), nil); recorder.Code != http.StatusUnauthorized {
		t.Errorf("wrong MFA code: status %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if recorder := postAdminLogin(router, loginBody(testAdminUser, "wrong-password", currentMFACode(t)), nil); recorder.Code != http.StatusUnauthorized {
		t.Errorf("valid MFA code with wrong password: status %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	recorder := postAdminLogin(router, loginBody(testAdminUser, testAdminPassword, currentMFACode(t)), nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("valid MFA code: status %d, want %d (%s)", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	assertAdminSessionCookie(t, recorder)
}

func basicAuthHeader(username, password string) http.Header {
	return http.Header{"Authorization": {"Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))}}
}

func TestApiLogInAdminBasic(t *testing.T) {
	router := setupAdminLogin(t, true, "")

	// No credentials yet: challenge, so the browser shows its prompt.
	recorder := postAdminLogin(router, "", nil)
	if recorder.Code != http.StatusUnauthorized || recorder.Header().Get("WWW-Authenticate") == "" {
		t.Errorf("no credentials: status %d, challenge %q", recorder.Code, recorder.Header().Get("WWW-Authenticate"))
	}

	// Wrong credentials: challenge again so the browser asks again.
	recorder = postAdminLogin(router, "", basicAuthHeader(testAdminUser, "wrong-password"))
	if recorder.Code != http.StatusUnauthorized || recorder.Header().Get("WWW-Authenticate") == "" {
		t.Errorf("wrong password: status %d, challenge %q", recorder.Code, recorder.Header().Get("WWW-Authenticate"))
	}

	recorder = postAdminLogin(router, "", basicAuthHeader(testAdminUser, testAdminPassword))
	if recorder.Code != http.StatusOK {
		t.Fatalf("correct credentials: status %d (%s)", recorder.Code, recorder.Body.String())
	}
	assertAdminSessionCookie(t, recorder)
}

func TestApiLogInAdminBasicWithMFA(t *testing.T) {
	// Basic no longer skips MFA: the code comes in the JSON body.
	router := setupAdminLogin(t, true, testMFASecret)
	credentials := basicAuthHeader(testAdminUser, testAdminPassword)

	recorder := postAdminLogin(router, "", credentials)
	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("Basic without MFA code: status %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	if recorder.Header().Get("WWW-Authenticate") != "" {
		t.Error("a missing MFA code re-prompted for the password")
	}

	recorder = postAdminLogin(router, `{"admin_mfa_code":"000000"}`, credentials)
	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("Basic with wrong MFA code: status %d, want %d", recorder.Code, http.StatusUnauthorized)
	}

	recorder = postAdminLogin(router, `{"admin_mfa_code":"`+currentMFACode(t)+`"}`, basicAuthHeader(testAdminUser, "wrong-password"))
	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("valid MFA code with wrong password: status %d, want %d", recorder.Code, http.StatusUnauthorized)
	}

	recorder = postAdminLogin(router, `{"admin_mfa_code":"`+currentMFACode(t)+`"}`, credentials)
	if recorder.Code != http.StatusOK {
		t.Fatalf("Basic with MFA code: status %d (%s)", recorder.Code, recorder.Body.String())
	}
	assertAdminSessionCookie(t, recorder)
}
