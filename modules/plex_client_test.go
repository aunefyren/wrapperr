package modules

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func pointPlexAt(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	oldAPI, oldApp, oldPublic := plexAPIBase, plexAppAuthURL, plexPublicURL
	t.Cleanup(func() { plexAPIBase, plexAppAuthURL, plexPublicURL = oldAPI, oldApp, oldPublic })
	SetPlexEndpoints(server.URL, "")
}

// A redirect from plex.tv is not followed: the request carries the user's
// Plex token.
func TestPlexClientDoesNotFollowRedirects(t *testing.T) {
	var canaryHits atomic.Int32
	canary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		canaryHits.Add(1)
		w.Write([]byte(`{"id":1}`))
	}))
	defer canary.Close()

	pointPlexAt(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, canary.URL+"/steal", http.StatusPermanentRedirect)
	})
	if _, err := PlexAuthValidateToken("secret-token", "client", "v"); err == nil {
		t.Fatal("a redirect reply was accepted")
	}
	if canaryHits.Load() != 0 {
		t.Fatal("the redirect was followed")
	}
}

func TestPlexValidateTokenRejectsBadReplies(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"401": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"errors":[{"code":1001}]}`))
		},
		"no user ID": func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"username":"x"}`)) },
		"not JSON":   func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`<html>`)) },
		"too large": func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"id":1,"username":"` + strings.Repeat("a", maxPlexResponseBytes) + `"}`))
		},
	} {
		t.Run(name, func(t *testing.T) {
			pointPlexAt(t, handler)
			if reply, err := PlexAuthValidateToken("token", "client", "v"); err == nil {
				t.Fatalf("accepted: %+v", reply.ID)
			}
		})
	}

	pointPlexAt(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"id":42,"username":"kari"}`)) })
	reply, err := PlexAuthValidateToken("token", "client", "v")
	if err != nil || reply.ID != 42 {
		t.Fatalf("valid reply: %v %v", reply, err)
	}
}
