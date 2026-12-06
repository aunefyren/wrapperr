package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/middlewares"
	"github.com/aunefyren/wrapperr/modules"
	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
)

// setupAdminSessions serves the admin login, logout, MFA routes and one
// route behind the admin middleware.
func setupAdminSessions(t *testing.T, mfaSecret string) *gin.Engine {
	t.Helper()
	router := setupAdminLogin(t, false, mfaSecret)
	router.POST("/api/logout", ApiLogout)
	admin := router.Group("/api", middlewares.AuthMiddleware(true))
	admin.POST("/mfa/activate", ApiActivateMFA)
	admin.POST("/mfa/disable", ApiDisableMFA)
	admin.POST("/validate/admin", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{"message": "ok"})
	})
	return router
}

func adminBearer(t *testing.T) string {
	t.Helper()
	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		t.Fatalf("GetAdminConfig: %v", err)
	}
	token, err := modules.CreateAdminToken(adminConfig.AdminUsername, adminConfig.SessionEpoch)
	if err != nil {
		t.Fatalf("CreateAdminToken: %v", err)
	}
	return token
}

func postWithBearer(router *gin.Engine, path, token, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

// sessionCookieValue returns the admin cookie a reply set, or "".
func sessionCookieValue(recorder *httptest.ResponseRecorder) string {
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == "wrapperr-admin" && cookie.MaxAge > 0 {
			return cookie.Value
		}
	}
	return ""
}

// Enabling or disabling MFA ends the admin's other sessions, and keeps the
// device that made the change signed in.
func TestMFAChangesEndOtherAdminSessions(t *testing.T) {
	router := setupAdminSessions(t, "")
	other := adminBearer(t)
	acting := adminBearer(t)

	code, _ := totp.GenerateCode(testMFASecret, time.Now())
	recorder := postWithBearer(router, "/api/mfa/activate", acting,
		`{"secret":"`+testMFASecret+`","admin_mfa_code":"`+code+`","admin_password":"`+testAdminPassword+`"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("activate: status %d: %s", recorder.Code, recorder.Body.String())
	}
	if postWithBearer(router, "/api/validate/admin", other, "{}").Code != http.StatusUnauthorized {
		t.Fatal("a session from before MFA was enabled is still accepted")
	}
	if postWithBearer(router, "/api/validate/admin", acting, "{}").Code != http.StatusUnauthorized {
		t.Fatal("the old token of the acting device is still accepted")
	}
	renewed := sessionCookieValue(recorder)
	if renewed == "" {
		t.Fatal("no new session cookie for the device that enabled MFA")
	}
	if code := postWithBearer(router, "/api/validate/admin", renewed, "{}").Code; code != http.StatusOK {
		t.Fatalf("renewed session: status %d", code)
	}

	recorder = postWithBearer(router, "/api/mfa/disable", renewed, `{"admin_password":"`+testAdminPassword+`"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("disable: status %d: %s", recorder.Code, recorder.Body.String())
	}
	if postWithBearer(router, "/api/validate/admin", renewed, "{}").Code != http.StatusUnauthorized {
		t.Fatal("a session from before MFA was disabled is still accepted")
	}
	if sessionCookieValue(recorder) == "" {
		t.Fatal("no new session cookie for the device that disabled MFA")
	}
}

// Admin logout ends the admin's sessions everywhere, but only when the
// request carries a valid admin session.
func TestAdminLogoutEndsAdminSessions(t *testing.T) {
	router := setupAdminSessions(t, "")
	stolen := adminBearer(t)

	if code := postWithBearer(router, "/api/logout", "", `{"session":"admin"}`).Code; code != http.StatusOK {
		t.Fatalf("anonymous logout: status %d", code)
	}
	if postWithBearer(router, "/api/validate/admin", stolen, "{}").Code != http.StatusOK {
		t.Fatal("an anonymous logout ended the admin's sessions")
	}

	if code := postWithBearer(router, "/api/logout", adminBearer(t), `{"session":"admin"}`).Code; code != http.StatusOK {
		t.Fatalf("logout: status %d", code)
	}
	if postWithBearer(router, "/api/validate/admin", stolen, "{}").Code != http.StatusUnauthorized {
		t.Fatal("a copy of the admin session still works after logout")
	}
}

// Plex user sessions are not affected by the admin epoch.
func TestAdminEpochLeavesUserTokens(t *testing.T) {
	setupAdminSessions(t, "")
	config, _ := files.GetConfig()
	adminConfig, _ := files.GetAdminConfig()

	token, err := modules.CreateToken("Plex Auth", false, "plex-token")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	if _, err := files.EndAdminSessions(); err != nil {
		t.Fatalf("EndAdminSessions: %v", err)
	}
	adminConfig, _ = files.GetAdminConfig()
	if _, _, err := middlewares.AuthGetPayloadFromAuthorization("Bearer "+token, config, adminConfig); err != nil {
		t.Fatalf("user token refused after the admin epoch changed: %v", err)
	}
}
