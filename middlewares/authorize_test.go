package middlewares

import (
	"encoding/base64"
	"net/http"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/modules"
)

const testPrivateKey = "0123456789012345678901234567890123456789"

func basicHeader(raw string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(raw))
}

// These cases are all decided before the password is checked, so they need no
// admin.json on disk. A correct Basic login is covered end to end.
func TestAuthGetPayloadFromAuthorizationRejects(t *testing.T) {
	basicOn := models.WrapperrConfig{PrivateKey: testPrivateKey, BasicAuth: true}
	basicOff := models.WrapperrConfig{PrivateKey: testPrivateKey, BasicAuth: false}
	admin := models.AdminConfig{AdminUsername: "fakeadmin", AdminPassword: "unused-hash"}
	adminMFA := models.AdminConfig{AdminUsername: "fakeadmin", AdminPassword: "unused-hash", AdminMFASecret: "JBSWY3DPEHPK3PXP"}

	tests := []struct {
		name        string
		header      string
		config      models.WrapperrConfig
		adminConfig models.AdminConfig
		status      int
	}{
		{"missing header", "", basicOn, admin, http.StatusUnauthorized},
		{"unknown scheme", "Token abc", basicOn, admin, http.StatusUnauthorized},
		{"Basic while basic_auth is off", basicHeader("fakeadmin:fake-pass-123"), basicOff, admin, http.StatusUnauthorized},
		{"Basic while MFA is enrolled", basicHeader("fakeadmin:fake-pass-123"), basicOn, adminMFA, http.StatusUnauthorized},
		{"Basic without a colon", basicHeader("nocolonhere"), basicOn, admin, http.StatusBadRequest},
		{"Basic with bad base64", "Basic !!!", basicOn, admin, http.StatusBadRequest},
		{"lowercase basic with bad base64", "basic !!!", basicOn, admin, http.StatusBadRequest},
		{"lowercase basic while basic_auth is off", "basic " + base64.StdEncoding.EncodeToString([]byte("fakeadmin:fake-pass-123")), basicOff, admin, http.StatusUnauthorized},
		{"scheme without a separator", "Bearertoken", basicOn, admin, http.StatusUnauthorized},
		{"empty bearer token", "Bearer ", basicOn, admin, http.StatusUnauthorized},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload, status, err := AuthGetPayloadFromAuthorization(test.header, test.config, test.adminConfig)
			if err == nil {
				t.Fatal("expected an error")
			}
			if status != test.status {
				t.Fatalf("status = %d, want %d", status, test.status)
			}
			if payload.Admin {
				t.Fatal("an admin payload was returned on error")
			}
		})
	}
}

func TestAuthGetPayloadFromAuthorizationBearer(t *testing.T) {
	config := models.WrapperrConfig{PrivateKey: testPrivateKey}
	token, _, err := modules.CreateTokenTwo(testPrivateKey, "fakeadmin", true, "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateTokenTwo: %v", err)
	}

	payload, status, err := AuthGetPayloadFromAuthorization("Bearer "+token, config, models.AdminConfig{})
	if err != nil || status != http.StatusOK || !payload.Admin {
		t.Fatalf("valid bearer token rejected: status %d, err %v, admin %t", status, err, payload.Admin)
	}

	// The scheme name is case-insensitive.
	for _, scheme := range []string{"bearer", "BEARER", "BeArEr"} {
		payload, status, err := AuthGetPayloadFromAuthorization(scheme+" "+token, config, models.AdminConfig{})
		if err != nil || status != http.StatusOK || !payload.Admin {
			t.Fatalf("scheme %q rejected: status %d, err %v", scheme, status, err)
		}
	}

	if _, status, err := AuthGetPayloadFromAuthorization("Bearer not-a-token", config, models.AdminConfig{}); err == nil || status != http.StatusUnauthorized {
		t.Fatalf("invalid bearer token accepted: status %d, err %v", status, err)
	}
}
