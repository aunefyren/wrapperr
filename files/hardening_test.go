package files

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/models"
)

// A misbehaving Tautulli must not be able to fill the disk with one poster.
func TestDownloadPosterRejectsOversizedImage(t *testing.T) {
	dir := usePosterDir(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		chunk := make([]byte, 1<<20)
		for written := 0; written <= maxPosterBytes; written += len(chunk) {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	host, port, _ := net.SplitHostPort(server.Listener.Addr().String())
	portNumber, _ := strconv.Atoi(port)
	tautulli := models.TautulliConfig{TautulliName: "huge", TautulliIP: host, TautulliPort: portNumber, TautulliApiKey: "fake"}

	if _, err := DownloadPoster(tautulli, "/library/metadata/7/thumb", 7); err == nil {
		t.Fatal("an oversized poster was accepted")
	}

	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			t.Errorf("file left behind: %s", path)
		}
		return nil
	})
}

func TestRemoveStaleTempFiles(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "posters", "abc")
	if err := os.MkdirAll(sub, 0700); err != nil {
		t.Fatal(err)
	}

	old := time.Now().Add(-2 * staleTempFileAge)
	write := func(path string, stale bool) {
		t.Helper()
		if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
		if stale {
			if err := os.Chtimes(path, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}

	files := map[string]bool{ // path -> should survive
		filepath.Join(dir, ".users.json.tmp-123"): false,
		filepath.Join(dir, "config-99.json.tmp"):  false,
		filepath.Join(dir, ".cache.json.tmp-456"): true, // recent: may still be written
		filepath.Join(dir, "users.json"):          true,
		filepath.Join(sub, "42.jpg.tmp-789"):      true, // subdirectory, not recursive
		filepath.Join(sub, "42.jpg"):              true,
	}
	for path := range files {
		write(path, !strings.Contains(path, ".cache.json.tmp-"))
	}

	if err := RemoveStaleTempFiles(dir, false); err != nil {
		t.Fatalf("RemoveStaleTempFiles: %v", err)
	}
	for path, survive := range files {
		_, err := os.Stat(path)
		if exists := err == nil; exists != survive {
			t.Errorf("%s: exists=%v, want %v", filepath.Base(path), exists, survive)
		}
	}

	if err := RemoveStaleTempFiles(filepath.Join(dir, "posters"), true); err != nil {
		t.Fatalf("RemoveStaleTempFiles recursive: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sub, "42.jpg.tmp-789")); err == nil {
		t.Error("stale poster temp file survived a recursive clean")
	}
	if _, err := os.Stat(filepath.Join(sub, "42.jpg")); err != nil {
		t.Error("a poster was removed")
	}

	if err := RemoveStaleTempFiles(filepath.Join(dir, "missing"), true); err != nil {
		t.Errorf("missing directory: %v", err)
	}
}
