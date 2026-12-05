package routes

import (
	"net/http"
	"testing"

	"github.com/aunefyren/wrapperr/models"
)

func TestApplyShareLinkFunctionsReplacesStoredText(t *testing.T) {
	// Links saved before page text stopped being stored still hold whatever
	// the creator sent. The configured text must replace it.
	link := models.WrapperrShareLink{}
	link.Content.Functions.StatsIntroTitle = "<img src=x onerror=alert(1)>"
	link.Content.Data.User.Name = "user"

	config := models.WrapperrConfig{}
	config.WrapperrCustomize.StatsIntroTitle = "Configured title"

	applyShareLinkFunctions(&link, config)

	if link.Content.Functions.StatsIntroTitle != "Configured title" {
		t.Errorf("StatsIntroTitle = %q, expected the configured text", link.Content.Functions.StatsIntroTitle)
	}
	if link.Content.Data.User.Name != "user" {
		t.Errorf("Data was changed: user name = %q", link.Content.Data.User.Name)
	}
}

func TestShareLinkStatisticsRequiresUser(t *testing.T) {
	// Without Plex Auth the user ID comes from the request. No ID means there
	// is nothing to build, and the request must not fall back to its own data.
	_, status, err := shareLinkStatistics(0, "user", models.WrapperrConfig{}, models.AdminConfig{})
	if err == nil {
		t.Error("shareLinkStatistics(0) returned no error")
	}
	if status != http.StatusBadRequest {
		t.Errorf("status = %d, expected %d", status, http.StatusBadRequest)
	}
}

func TestShareLinkStatisticsRequiresUserNameWithoutPlexAuth(t *testing.T) {
	// Without Plex Auth an ID alone must not be enough: the statistics page
	// needs the user name, so a share link needs it as well.
	_, status, err := shareLinkStatistics(1001, "", models.WrapperrConfig{PlexAuth: false}, models.AdminConfig{})
	if err == nil {
		t.Error("shareLinkStatistics(1001, \"\") returned no error without Plex Auth")
	}
	if status != http.StatusBadRequest {
		t.Errorf("status = %d, expected %d", status, http.StatusBadRequest)
	}
}
