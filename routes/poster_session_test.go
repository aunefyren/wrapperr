package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/modules"
	"github.com/gin-gonic/gin"
)

// With Plex Auth, poster downloads need a Plex user session, as the
// statistics do. An admin session used to be accepted too.
func TestApiDownloadPosterNeedsUserSessionWithPlexAuth(t *testing.T) {
	if err := files.SetConfigDir(t.TempDir()); err != nil {
		t.Fatalf("SetConfigDir: %v", err)
	}
	t.Cleanup(func() { files.SetConfigDir("./config") })

	config := models.WrapperrConfig{
		WrapperrVersion: "{{RELEASE_TAG}}",
		Timezone:        "Europe/Paris",
		WrappedStart:    1,
		WrappedEnd:      2,
		PrivateKey:      testPrivateKey,
		PlexAuth:        true,
		TautulliConfig:  testServers(),
	}
	config.WrapperrCustomize.EnablePosters = true
	if err := files.SaveConfig(config); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	token := func(admin bool, plexToken string) string {
		signed, _, err := modules.CreateTokenTwo(testPrivateKey, "someone", admin, plexToken, time.Now().Add(time.Hour))
		if err != nil {
			t.Fatalf("CreateTokenTwo: %v", err)
		}
		return "Bearer " + signed
	}

	router := gin.New()
	router.POST("/api/download/poster", ApiDownloadPoster)
	send := func(authorization string) int {
		// An invalid thumb path: an authorised request stops at that check.
		request := httptest.NewRequest(http.MethodPost, "/api/download/poster", strings.NewReader(`{"server_hash":"x","rating_key":1,"thumb_path":""}`))
		request.Header.Set("Content-Type", "application/json")
		if authorization != "" {
			request.Header.Set("Authorization", authorization)
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		return recorder.Code
	}

	if code := send(""); code != http.StatusUnauthorized {
		t.Errorf("no session: got %d, want 401", code)
	}
	if code := send(token(true, "")); code != http.StatusUnauthorized {
		t.Errorf("admin session: got %d, want 401", code)
	}
	if code := send(token(false, "plex-token")); code != http.StatusBadRequest {
		t.Errorf("Plex user session: got %d, want 400 from the thumb path check", code)
	}
}
