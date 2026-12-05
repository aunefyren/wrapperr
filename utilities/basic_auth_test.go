package utilities

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aunefyren/wrapperr/models"
	"github.com/gin-gonic/gin"
)

func basicAuthContext(t *testing.T, username, password string, withHeader bool) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/api/login/admin", nil)
	if withHeader {
		context.Request.SetBasicAuth(username, password)
	}
	return context, recorder
}

func TestValidateBasicAuth(t *testing.T) {
	hash, err := HashAndSalt("fake-pass-123")
	if err != nil {
		t.Fatalf("HashAndSalt: %v", err)
	}
	adminConfig := models.AdminConfig{AdminUsername: "fakeadmin", AdminPassword: hash}

	t.Run("missing header is an error", func(t *testing.T) {
		context, recorder := basicAuthContext(t, "", "", false)
		if err := ValidateBasicAuth(context, adminConfig); err == nil {
			t.Fatal("expected an error when no Basic header is sent")
		}
		if recorder.Code != http.StatusUnauthorized || recorder.Header().Get("WWW-Authenticate") == "" {
			t.Fatalf("expected a 401 Basic challenge, got %d %q", recorder.Code, recorder.Header().Get("WWW-Authenticate"))
		}
	})

	t.Run("wrong password is an error", func(t *testing.T) {
		context, _ := basicAuthContext(t, "fakeadmin", "wrong-pass", true)
		if err := ValidateBasicAuth(context, adminConfig); err == nil {
			t.Fatal("expected an error for a wrong password")
		}
	})

	t.Run("correct credentials pass", func(t *testing.T) {
		context, _ := basicAuthContext(t, "fakeadmin", "fake-pass-123", true)
		if err := ValidateBasicAuth(context, adminConfig); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
}
