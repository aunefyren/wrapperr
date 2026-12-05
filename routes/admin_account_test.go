package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/utilities"
	"github.com/gin-gonic/gin"
	"github.com/pquerna/otp/totp"
)

// setupAdminAccount is setupAdminLogin plus the account routes, called
// directly (the admin session check is the middleware's job).
func setupAdminAccount(t *testing.T, mfaSecret string) *gin.Engine {
	t.Helper()
	router := setupAdminLogin(t, false, mfaSecret)
	router.POST("/api/update/admin", ApiUpdateAdmin)
	router.POST("/api/mfa/activate", ApiActivateMFA)
	return router
}

func postJSONTo(router *gin.Engine, path string, body any) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(raw)))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

// The update route checked the new username but never saved it.
func TestApiUpdateAdminChangesUsernameAndPassword(t *testing.T) {
	router := setupAdminAccount(t, "")
	before, _ := files.GetConfig()

	recorder := postJSONTo(router, "/api/update/admin", map[string]string{
		"admin_password_original": testAdminPassword,
		"admin_username":          "newadmin",
		"admin_password":          "new-pass-456",
	})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body.String())
	}

	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		t.Fatalf("GetAdminConfig: %v", err)
	}
	if adminConfig.AdminUsername != "newadmin" {
		t.Errorf("username = %q, want newadmin", adminConfig.AdminUsername)
	}
	if !utilities.ComparePasswords(adminConfig.AdminPassword, "new-pass-456") {
		t.Error("new password not saved")
	}

	after, _ := files.GetConfig()
	if after.PrivateKey == before.PrivateKey {
		t.Error("private key not rotated, old sessions stay valid")
	}

	if code := postAdminLogin(router, loginBody("newadmin", "new-pass-456", ""), nil).Code; code != http.StatusOK {
		t.Errorf("login with the new username: status %d", code)
	}
}

func TestApiUpdateAdminRejectsWrongPassword(t *testing.T) {
	router := setupAdminAccount(t, "")

	recorder := postJSONTo(router, "/api/update/admin", map[string]string{
		"admin_password_original": "wrong-password",
		"admin_username":          "newadmin",
		"admin_password":          "new-pass-456",
	})
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", recorder.Code)
	}
	adminConfig, _ := files.GetAdminConfig()
	if adminConfig.AdminUsername != testAdminUser {
		t.Errorf("username changed to %q without the password", adminConfig.AdminUsername)
	}
}

// Enabling MFA needs the admin password, so a stolen session cannot enable it
// with the attacker's own secret and lock the admin out.
func TestApiActivateMFARequiresPassword(t *testing.T) {
	router := setupAdminAccount(t, "")

	code, err := totp.GenerateCode(testMFASecret, time.Now())
	if err != nil {
		t.Fatalf("GenerateCode: %v", err)
	}

	for _, password := range []string{"", "wrong-password"} {
		recorder := postJSONTo(router, "/api/mfa/activate", map[string]string{
			"secret":         testMFASecret,
			"admin_mfa_code": code,
			"admin_password": password,
		})
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("password %q: status %d, want 401", password, recorder.Code)
		}
		if _, mfa, _ := files.GetAdminState(); mfa {
			t.Fatalf("password %q: MFA was enabled", password)
		}
	}

	recorder := postJSONTo(router, "/api/mfa/activate", map[string]string{
		"secret":         testMFASecret,
		"admin_mfa_code": code,
		"admin_password": testAdminPassword,
	})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body.String())
	}
	if _, mfa, _ := files.GetAdminState(); !mfa {
		t.Fatal("MFA not enabled with the right password and code")
	}
}
