package routes

import (
	"net/http"
	"strings"
	"testing"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/utilities"
	"github.com/gin-gonic/gin"
)

const testLinkHash = "11111111-2222-3333-4444-555555555555"

func setupShareLinkLookup(t *testing.T, date string) *gin.Engine {
	t.Helper()
	router := setupAdminLogin(t, false, "")
	router.POST("/api/get/share-link", ApiGetShareLink)
	if _, err := files.UpdateConfig(func(config *models.WrapperrConfig) error {
		config.PlexAuth = true
		config.CreateShareLinks = true
		return nil
	}); err != nil {
		t.Fatalf("UpdateConfig: %v", err)
	}
	link := models.WrapperrShareLink{UserID: 1002, Hash: testLinkHash, Date: date}
	if err := files.SaveLink(&link, true); err != nil {
		t.Fatalf("SaveLink: %v", err)
	}
	return router
}

// A wrong hash gets the same answer whether or not the user has a link,
// expired or not, and a lookup never writes the link file.
func TestGetShareLinkHidesExpiredLinksBehindTheHash(t *testing.T) {
	router := setupShareLinkLookup(t, utilities.Now().AddDate(0, 0, -30).Format("2006-01-02"))

	wrong := postJSONTo(router, "/api/get/share-link", map[string]string{"hash": "1002-00000000-0000-0000-0000-000000000000"})
	missing := postJSONTo(router, "/api/get/share-link", map[string]string{"hash": "1005-00000000-0000-0000-0000-000000000000"})
	if wrong.Code != missing.Code || wrong.Body.String() != missing.Body.String() {
		t.Fatalf("wrong hash for an existing link: %d %s; no link: %d %s", wrong.Code, wrong.Body, missing.Code, missing.Body)
	}

	right := postJSONTo(router, "/api/get/share-link", map[string]string{"hash": "1002-" + testLinkHash})
	if right.Code != http.StatusBadRequest || !strings.Contains(right.Body.String(), "expired") {
		t.Fatalf("right hash for an expired link: %d %s", right.Code, right.Body)
	}

	stored, err := files.GetLink("1002")
	if err != nil {
		t.Fatalf("GetLink: %v", err)
	}
	if stored.Expired {
		t.Fatal("a lookup rewrote the link file")
	}
}

func TestGetShareLinkServesValidLink(t *testing.T) {
	router := setupShareLinkLookup(t, utilities.Now().Format("2006-01-02"))
	if code := postJSONTo(router, "/api/get/share-link", map[string]string{"hash": "1002-" + testLinkHash}).Code; code != http.StatusCreated {
		t.Fatalf("status %d, want 201", code)
	}
}

// Links stored before the year top lists were built without viewer data still
// carry the first viewer of each title; they are served without it.
func TestGetShareLinkScrubsStoredYearLists(t *testing.T) {
	date := utilities.Now().Format("2006-01-02")
	router := setupShareLinkLookup(t, date)

	leaked := models.TautulliEntry{MediaType: "movie", Title: "Shared Movie", Year: 2001, Plays: 3, Duration: 9000,
		User: "victim_plex_name", FriendlyName: "Victim Friendly", UserID: 98765, RowID: 99, Date: 1772366400}
	link := models.WrapperrShareLink{UserID: 1002, Hash: testLinkHash, Date: date}
	link.Content.Data.YearStats.YearMovies.Data.MoviesDuration = []models.TautulliEntry{leaked}
	link.Content.Data.YearStats.YearShows.Data.ShowsPlays = []models.TautulliEntry{{MediaType: "episode", GrandparentTitle: "Shared Show",
		GrandparentRatingKey: 7, Title: "Secret Episode", User: "victim_plex_name", UserID: 98765}}
	if err := files.SaveLink(&link, true); err != nil {
		t.Fatalf("SaveLink: %v", err)
	}

	reply := postJSONTo(router, "/api/get/share-link", map[string]string{"hash": "1002-" + testLinkHash})
	if reply.Code != http.StatusCreated {
		t.Fatalf("status %d, want 201: %s", reply.Code, reply.Body)
	}
	body := reply.Body.String()
	for _, secret := range []string{"victim_plex_name", "Victim Friendly", "98765", "1772366400", "Secret Episode"} {
		if strings.Contains(body, secret) {
			t.Errorf("served link contains %q: %s", secret, body)
		}
	}
	if !strings.Contains(body, "Shared Movie") || !strings.Contains(body, "Shared Show") || !strings.Contains(body, `"plays":3`) {
		t.Errorf("served link lost the year lists: %s", body)
	}
}
