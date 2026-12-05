package modules

import (
	"strings"
	"testing"
)

func TestPlexEndpointDefaults(t *testing.T) {
	SetPlexEndpoints("", "")

	if plexAPIBase != "https://plex.tv" {
		t.Fatalf("unexpected default API base %q", plexAPIBase)
	}
	if GetPlexPublicURL() != "" {
		t.Fatalf("public URL should be empty by default, got %q", GetPlexPublicURL())
	}
	loginURL := GetLoginURLString("client", "code", "http://wrapperr.local/")
	if !strings.HasPrefix(loginURL, "https://app.plex.tv/auth#?") {
		t.Fatalf("unexpected default login URL %q", loginURL)
	}
}

func TestPlexEndpointOverride(t *testing.T) {
	t.Cleanup(func() { SetPlexEndpoints("", "") })

	SetPlexEndpoints("http://mock-plex:8080/", "http://localhost:8183")

	if plexAPIBase != "http://mock-plex:8080" {
		t.Fatalf("API base not overridden, got %q", plexAPIBase)
	}
	if GetPlexPublicURL() != "http://localhost:8183" {
		t.Fatalf("public URL not overridden, got %q", GetPlexPublicURL())
	}
	loginURL := GetLoginURLString("client", "code", "http://wrapperr.local/")
	if !strings.HasPrefix(loginURL, "http://localhost:8183/auth#?") {
		t.Fatalf("login URL does not use the public override: %q", loginURL)
	}
}

func TestPlexEndpointOverrideAPIOnly(t *testing.T) {
	t.Cleanup(func() { SetPlexEndpoints("", "") })

	SetPlexEndpoints("http://localhost:8183", "")

	if GetPlexPublicURL() != "http://localhost:8183" {
		t.Fatalf("public URL should fall back to the API base, got %q", GetPlexPublicURL())
	}
}
