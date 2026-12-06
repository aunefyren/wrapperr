package modules

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testKey = "0123456789012345678901234567890123456789"

func TestSessionTokenEncryptsPlexToken(t *testing.T) {
	token, _, err := CreateTokenTwo(testKey, "Plex Auth", false, "plex-secret-token", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateTokenTwo: %v", err)
	}

	// The claims are only base64: the Plex token must not appear in them.
	parts := strings.Split(token, ".")
	claims, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode claims: %v", err)
	}
	if strings.Contains(string(claims), "plex-secret-token") || strings.Contains(string(claims), "authtoken") {
		t.Fatalf("Plex token readable in claims: %s", claims)
	}

	payload, err := ParseToken(token, testKey)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if payload.AuthToken != "plex-secret-token" {
		t.Fatalf("AuthToken = %q, want the Plex token", payload.AuthToken)
	}
}

func TestSessionTokenAdminHasNoPlexToken(t *testing.T) {
	token, _, err := CreateTokenTwo(testKey, "admin", true, "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("CreateTokenTwo: %v", err)
	}
	payload, err := ParseToken(token, testKey)
	if err != nil || !payload.Admin || payload.AuthToken != "" || payload.PlexToken != "" {
		t.Fatalf("admin token: payload %+v, err %v", payload, err)
	}
}

func TestSessionTokenRejectsTamperedPlexToken(t *testing.T) {
	// A claim sealed with another key (or edited) fails even when the JWT
	// signature itself is valid.
	sealed, err := sealPlexToken("another-private-key-another-private-key", "plex-secret-token")
	if err != nil {
		t.Fatalf("sealPlexToken: %v", err)
	}
	payload, err := NewPayload("Plex Auth", false, "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("NewPayload: %v", err)
	}
	payload.PlexToken = sealed
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, payload).SignedString([]byte(testKey))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if _, err := ParseToken(token, testKey); err == nil {
		t.Fatal("token with a Plex token sealed under another key was accepted")
	}
}

func TestSessionTokenIgnoresLegacyPlainClaim(t *testing.T) {
	// Older versions put the Plex token in a readable "authtoken" claim. Such
	// a token still verifies, but yields no Plex token, so Plex routes reject
	// it and the user signs in again.
	claims := jwt.MapClaims{
		"id":        "00000000-0000-0000-0000-000000000000",
		"username":  "Plex Auth",
		"admin":     false,
		"authtoken": "plex-secret-token",
		"exp":       time.Now().Add(time.Hour).Unix(),
		"nbf":       time.Now().Add(-time.Minute).Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testKey))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	payload, err := ParseToken(token, testKey)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if payload.AuthToken != "" {
		t.Fatalf("legacy plain claim was used: AuthToken = %q", payload.AuthToken)
	}
}

func TestSessionTokenRejectsOtherAlgorithms(t *testing.T) {
	payload, _ := NewPayload("admin", true, "", time.Now().Add(time.Hour))
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS512, payload).SignedString([]byte(testKey))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if _, err := ParseToken(token, testKey); err == nil {
		t.Fatal("HS512 token accepted")
	}
}

// signWithNotBefore signs an admin token whose not-before time is notBefore.
func signWithNotBefore(t *testing.T, notBefore time.Time) string {
	t.Helper()
	payload, err := NewPayload("admin", true, "", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("NewPayload: %v", err)
	}
	payload.NotBefore = jwt.NewNumericDate(notBefore)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, payload).SignedString([]byte(testKey))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return token
}

// A token is used the moment it is issued. If the clock steps back in
// between (NTP, a VM or container resync), its not-before time is slightly
// in the future; that must not end a fresh login.
func TestTokenToleratesSmallClockStep(t *testing.T) {
	token := signWithNotBefore(t, time.Now().Add(5*time.Second))
	if _, err := ParseToken(token, testKey); err != nil {
		t.Fatalf("ParseToken refused a token 5s ahead: %v", err)
	}
	if err := ValidateToken(token, testKey); err != nil {
		t.Fatalf("ValidateToken refused a token 5s ahead: %v", err)
	}
}

func TestTokenRejectsFarFutureNotBefore(t *testing.T) {
	token := signWithNotBefore(t, time.Now().Add(tokenClockLeeway+time.Minute))
	if _, err := ParseToken(token, testKey); err == nil {
		t.Fatal("ParseToken accepted a token not valid for another two minutes")
	}
	if err := ValidateToken(token, testKey); err == nil {
		t.Fatal("ValidateToken accepted a token not valid for another two minutes")
	}
}

// The leeway applies to the not-before time only: an expired token stays
// expired.
func TestTokenExpiryHasNoLeeway(t *testing.T) {
	token, _, err := CreateTokenTwo(testKey, "admin", true, "", time.Now().Add(-5*time.Second))
	if err != nil {
		t.Fatalf("CreateTokenTwo: %v", err)
	}
	if _, err := ParseToken(token, testKey); err == nil {
		t.Fatal("ParseToken accepted a token that expired 5s ago")
	}
}
