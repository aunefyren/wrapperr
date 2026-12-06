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
// statistics do, except for the posters of a share link. An admin session
// used to be accepted too.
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
	send := func(authorization string, ratingKey string) int {
		// An unknown server: an authorised request stops at that check.
		request := httptest.NewRequest(http.MethodPost, "/api/download/poster", strings.NewReader(`{"server_hash":"x","rating_key":`+ratingKey+`,"thumb_path":"/library/metadata/`+ratingKey+`/thumb"}`))
		request.Header.Set("Content-Type", "application/json")
		if authorization != "" {
			request.Header.Set("Authorization", authorization)
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		return recorder.Code
	}

	if code := send("", "1"); code != http.StatusUnauthorized {
		t.Errorf("no session: got %d, want 401", code)
	}
	if code := send(token(true, ""), "1"); code != http.StatusUnauthorized {
		t.Errorf("admin session: got %d, want 401", code)
	}
	if code := send(token(false, "plex-token"), "1"); code != http.StatusNotFound {
		t.Errorf("Plex user session: got %d, want 404 from the server check", code)
	}

	// The posters of a share link being viewed need no session: viewing the
	// link queues them anyway, and its viewers usually have none.
	var shared models.WrapperrStatisticsReply
	shared.User.UserMovies.Data.UserMovieOldest.TautulliServerHash = "x"
	shared.User.UserMovies.Data.UserMovieOldest.RatingKey = 2
	shared.User.UserMovies.Data.UserMovieOldest.Thumb = "/library/metadata/2/thumb"
	files.RegisterSharedPosterReferences(shared)
	if code := send("", "2"); code != http.StatusNotFound {
		t.Errorf("share link poster without a session: got %d, want 404 from the server check", code)
	}
	if code := send("", "1"); code != http.StatusUnauthorized {
		t.Errorf("other poster without a session after a share link view: got %d, want 401", code)
	}
}
