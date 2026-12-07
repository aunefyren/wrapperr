package routes

import (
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
	"golang.org/x/crypto/bcrypt"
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
	adminBefore, _ := files.GetAdminConfig()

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

	// The admin sessions end through the epoch; the signing key, and with it
	// the Plex user sessions, stay.
	after, _ := files.GetConfig()
	if after.PrivateKey != before.PrivateKey {
		t.Error("private key rotated, which logs out every Plex user")
	}
	if adminConfig.SessionEpoch != adminBefore.SessionEpoch+1 {
		t.Errorf("session epoch = %d, want %d", adminConfig.SessionEpoch, adminBefore.SessionEpoch+1)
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

// Hashes made with the old bcrypt.MinCost are replaced at the next login.
func TestApiLogInAdminUpgradesWeakHash(t *testing.T) {
	router := setupAdminAccount(t, "")

	weak, err := bcrypt.GenerateFromPassword([]byte(testAdminPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword: %v", err)
	}
	if err := files.SaveAdminConfig(models.AdminConfig{AdminUsername: testAdminUser, AdminPassword: string(weak)}); err != nil {
		t.Fatalf("SaveAdminConfig: %v", err)
	}

	if code := postAdminLogin(router, loginBody(testAdminUser, "wrong-password", ""), nil).Code; code != http.StatusUnauthorized {
		t.Fatalf("wrong password: status %d", code)
	}
	if stored, _ := files.GetAdminConfig(); stored.AdminPassword != string(weak) {
		t.Fatal("hash changed after a failed login")
	}

	if code := postAdminLogin(router, loginBody(testAdminUser, testAdminPassword, ""), nil).Code; code != http.StatusOK {
		t.Fatalf("login: status %d", code)
	}
	stored, _ := files.GetAdminConfig()
	cost, err := bcrypt.Cost([]byte(stored.AdminPassword))
	if err != nil || cost < bcrypt.DefaultCost {
		t.Fatalf("hash cost after login = %d (%v), want at least %d", cost, err, bcrypt.DefaultCost)
	}
	if code := postAdminLogin(router, loginBody(testAdminUser, testAdminPassword, ""), nil).Code; code != http.StatusOK {
		t.Fatalf("login with the upgraded hash: status %d", code)
	}
}

func TestHashAndSaltUsesDefaultCost(t *testing.T) {
	hash, err := utilities.HashAndSalt("some-password")
	if err != nil {
		t.Fatalf("HashAndSalt: %v", err)
	}
	if cost, _ := bcrypt.Cost([]byte(hash)); cost < bcrypt.DefaultCost {
		t.Fatalf("cost %d, want at least %d", cost, bcrypt.DefaultCost)
	}
	if utilities.PasswordNeedsRehash(hash) {
		t.Fatal("a fresh hash should not need a rehash")
	}
}

// An unknown user ID is the caller's mistake, not a server failure.
func TestApiGetUserUnknownIsNotFound(t *testing.T) {
	router := setupAdminLogin(t, false, "")
	router.POST("/api/get/users/:userId", ApiGetUser)
	if err := files.SaveUsers([]models.WrapperrUser{{UserID: 1, User: "kari", Active: true}}); err != nil {
		t.Fatalf("SaveUsers: %v", err)
	}

	if recorder := postJSONTo(router, "/api/get/users/1", nil); recorder.Code != http.StatusOK {
		t.Fatalf("known user: status %d, body %s", recorder.Code, recorder.Body.String())
	}
	if recorder := postJSONTo(router, "/api/get/users/2", nil); recorder.Code != http.StatusNotFound {
		t.Fatalf("unknown user: status %d, want 404, body %s", recorder.Code, recorder.Body.String())
	}
}
