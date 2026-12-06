package middlewares

import (
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/models"
	"github.com/golang-jwt/jwt/v5"
)

// An admin token issued under an older session epoch is refused.
func TestAdminTokenNeedsCurrentEpoch(t *testing.T) {
	config := models.WrapperrConfig{PrivateKey: testPrivateKey}
	token := adminTokenWithEpoch(t, 3)

	if _, _, err := AuthGetPayloadFromAuthorization("Bearer "+token, config, models.AdminConfig{SessionEpoch: 3}); err != nil {
		t.Fatalf("current epoch refused: %v", err)
	}
	if _, _, err := AuthGetPayloadFromAuthorization("Bearer "+token, config, models.AdminConfig{SessionEpoch: 4}); err == nil {
		t.Fatal("token from an older epoch accepted")
	}
}

func adminTokenWithEpoch(t *testing.T, epoch int) string {
	t.Helper()
	payload := models.Payload{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		},
		Username:   "admin",
		Admin:      true,
		AdminEpoch: epoch,
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, payload).SignedString([]byte(testPrivateKey))
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	return token
}
