package files

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/models"
)

// usePosterDir points the poster cache at a temp directory for one test.
func usePosterDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	orig := posters_base_path
	posters_base_path = dir
	t.Cleanup(func() { posters_base_path = orig })
	return dir
}

// useKnownPosterRefs gives one test empty known-reference sets.
func useKnownPosterRefs(t *testing.T) {
	t.Helper()
	origKnown, origShared := knownPosterRefs, sharedPosterRefs
	knownPosterRefs, sharedPosterRefs = newPosterRefSet(100), newPosterRefSet(100)
	t.Cleanup(func() { knownPosterRefs, sharedPosterRefs = origKnown, origShared })
}

// waitForQueueIdle waits until the download workers have no job in flight.
func waitForQueueIdle(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		posterInflightMu.Lock()
		idle := len(posterInflight) == 0
		posterInflightMu.Unlock()
		if idle {
			// A worker clears its in-flight marker only after the download and
			// the cache limit check, so nothing is still touching the cache.
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("poster queue did not go idle")
}

// stubTautulli serves "IMG:<img>" for every pms_image_proxy request.
func stubTautulli(t *testing.T) models.TautulliConfig {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		fmt.Fprintf(w, "IMG:%s", r.URL.Query().Get("img"))
	}))
	t.Cleanup(server.Close)

	host, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var portNumber int
	fmt.Sscanf(port, "%d", &portNumber)

	return models.TautulliConfig{
		TautulliName:   "stub",
		TautulliIP:     host,
		TautulliPort:   portNumber,
		TautulliApiKey: "fake",
	}
}

// waitForPoster polls until the poster file holds the wanted content.
func waitForPoster(t *testing.T, path string, want string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(path); err == nil && string(data) == want {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	data, _ := os.ReadFile(path)
	t.Fatalf("poster %s: got %q, want %q", path, data, want)
}

func TestPosterReferencesFromStatisticsDownloadAndAreKnown(t *testing.T) {
	dir := usePosterDir(t)
	useKnownPosterRefs(t)
	config := stubTautulli(t)
	hash := GetTautulliServerHash(config)

	movie := PosterReference{ServerHash: hash, RatingKey: 7101, ThumbPath: "/library/metadata/7101/thumb/1700000000"}
	show := PosterReference{ServerHash: hash, RatingKey: 7300, ThumbPath: "/library/metadata/7300/thumb/1700000001"}
	// The longest-episode card pairs the show's rating key with the season's
	// thumb, so the two IDs legitimately differ.
	episode := PosterReference{ServerHash: hash, RatingKey: 7300, ThumbPath: "/library/metadata/7301/thumb/1700000002"}

	EnqueuePosters([]PosterReference{movie, show, episode}, []models.TautulliConfig{config}, 30)

	// Files are named after the thumb's metadata ID, so the show's poster and
	// the season thumb under the same rating key are two files.
	files := map[PosterReference]string{movie: "7101.jpg", show: "7300.jpg", episode: "7301.jpg"}
	for ref, name := range files {
		if !IsKnownPosterReference(ref) {
			t.Errorf("server-produced reference %+v is not known", ref)
		}
		waitForPoster(t, filepath.Join(dir, hash, name), "IMG:"+ref.ThumbPath)
	}
	waitForQueueIdle(t)
}

func TestSpoofedPosterReferencesAreUnknown(t *testing.T) {
	useKnownPosterRefs(t)
	config := stubTautulli(t)
	hash := GetTautulliServerHash(config)

	registerPosterReference(PosterReference{ServerHash: hash, RatingKey: 8101, ThumbPath: "/library/metadata/8101/thumb/1"})

	spoofed := []PosterReference{
		// A real title's rating key with another title's thumb.
		{ServerHash: hash, RatingKey: 8101, ThumbPath: "/library/metadata/8555/thumb"},
		// An arbitrary rating key with a valid-looking thumb.
		{ServerHash: hash, RatingKey: 999999001, ThumbPath: "/library/metadata/8101/thumb/1"},
		// A self-consistent pair the server never listed.
		{ServerHash: hash, RatingKey: 8102, ThumbPath: "/library/metadata/8102/thumb"},
		// The right pair on another server.
		{ServerHash: "0000000000000000", RatingKey: 8101, ThumbPath: "/library/metadata/8101/thumb/1"},
	}
	for _, ref := range spoofed {
		if IsKnownPosterReference(ref) {
			t.Errorf("spoofed reference %+v is known", ref)
		}
	}
}

func TestExtractKeepsReferencesSharingARatingKey(t *testing.T) {
	hash := "abcdef0123456789"
	showThumb := "/library/metadata/7300/thumb/1"
	seasonThumb := "/library/metadata/7301/thumb/2"

	var reply models.WrapperrStatisticsReply
	reply.User.UserShows.Data.ShowsDuration = []models.TautulliEntry{
		{TautulliServerHash: hash, RatingKey: 7300, Thumb: showThumb},
	}
	longest := &reply.User.UserShows.Data.EpisodeDurationLongest
	longest.TautulliServerHash, longest.RatingKey, longest.Thumb = hash, 7300, seasonThumb

	found := map[string]bool{}
	for _, ref := range ExtractUserPosterReferences(reply) {
		found[ref.ThumbPath] = true
	}
	// The client sends back whichever pair a card shows, so both must survive
	// extraction to be registered.
	if !found[showThumb] || !found[seasonThumb] {
		t.Fatalf("both references for rating key 7300 should be extracted, got %v", found)
	}
}

func TestSharedPosterReferencesNeedAValidThumb(t *testing.T) {
	useKnownPosterRefs(t)
	hash := "abcdef0123456789"

	var reply models.WrapperrStatisticsReply
	movie := models.TautulliEntry{TautulliServerHash: hash, RatingKey: 9101, Thumb: "/library/metadata/9101/thumb/1700000000"}
	forged := models.TautulliEntry{TautulliServerHash: hash, RatingKey: 9102, Thumb: "/library/metadata/9555/thumb"}
	invalid := models.TautulliEntry{TautulliServerHash: hash, RatingKey: 9103, Thumb: "/library/parts/9103/file.mkv"}
	reply.User.UserMovies.Data.MoviesDuration = []models.TautulliEntry{movie, forged, invalid}
	reply.User.UserShows.Data.EpisodeDurationLongest.TautulliServerHash = hash
	reply.User.UserShows.Data.EpisodeDurationLongest.RatingKey = 9200
	reply.User.UserShows.Data.EpisodeDurationLongest.Thumb = "/library/metadata/9201/thumb"

	RegisterSharedPosterReferences(reply)

	// A file is named after its own thumb, so even a thumb of another title
	// only stores that title's image under that title's name.
	if !IsKnownPosterReference(PosterReference{ServerHash: hash, RatingKey: 9101, ThumbPath: movie.Thumb}) {
		t.Error("share link reference is not known")
	}
	if !IsKnownPosterReference(PosterReference{ServerHash: hash, RatingKey: 9102, ThumbPath: forged.Thumb}) {
		t.Error("share link reference with another title's thumb is not known")
	}
	if !IsKnownPosterReference(PosterReference{ServerHash: hash, RatingKey: 9200, ThumbPath: "/library/metadata/9201/thumb"}) {
		t.Error("longest-episode share link reference is not known")
	}
	if IsKnownPosterReference(PosterReference{ServerHash: hash, RatingKey: 9103, ThumbPath: invalid.Thumb}) {
		t.Error("share link reference with an invalid thumb path is known")
	}
}

func TestPosterRefSetKeepsPreviousGeneration(t *testing.T) {
	set := newPosterRefSet(2)
	refs := []PosterReference{
		{ServerHash: "h", RatingKey: 1, ThumbPath: "/library/metadata/1/thumb"},
		{ServerHash: "h", RatingKey: 2, ThumbPath: "/library/metadata/2/thumb"},
		{ServerHash: "h", RatingKey: 3, ThumbPath: "/library/metadata/3/thumb"},
		{ServerHash: "h", RatingKey: 4, ThumbPath: "/library/metadata/4/thumb"},
		{ServerHash: "h", RatingKey: 5, ThumbPath: "/library/metadata/5/thumb"},
	}
	for _, ref := range refs {
		set.add(ref)
	}
	// Generations: {1,2} dropped, {3,4} previous, {5} current.
	for i, ref := range refs {
		if want := i >= 2; set.has(ref) != want {
			t.Errorf("reference %d known=%v, want %v", ref.RatingKey, !want, want)
		}
	}
}

func TestFloodingSharedReferencesKeepsStatisticsReferences(t *testing.T) {
	useKnownPosterRefs(t)
	hash := "abcdef0123456789"

	statsRef := PosterReference{ServerHash: hash, RatingKey: 9400, ThumbPath: "/library/metadata/9401/thumb"}
	registerPosterReference(statsRef)

	var reply models.WrapperrStatisticsReply
	for k := 1; k <= 1000; k++ {
		reply.User.UserMovies.Data.MoviesDuration = append(reply.User.UserMovies.Data.MoviesDuration,
			models.TautulliEntry{TautulliServerHash: hash, RatingKey: k, Thumb: fmt.Sprintf("/library/metadata/%d/thumb", k)})
	}
	RegisterSharedPosterReferences(reply)

	if !IsKnownPosterReference(statsRef) {
		t.Error("flooding share link references pushed out a statistics reference")
	}
}

func TestThumbMetadataID(t *testing.T) {
	cases := []struct {
		thumb string
		id    int
		ok    bool
	}{
		{"/library/metadata/123/thumb", 123, true},
		{"/library/metadata/123/thumb/1700000000", 123, true},
		{"/library/metadata/123/art/1700000000", 0, false},
		{"/library/metadata/abc/thumb", 0, false},
		{"/library/metadata/123/thumb/1/2", 0, false},
		{"/other/123/thumb", 0, false},
	}
	for _, c := range cases {
		id, ok := thumbMetadataID(c.thumb)
		if id != c.id || ok != c.ok {
			t.Errorf("thumbMetadataID(%q) = %d, %v; want %d, %v", c.thumb, id, ok, c.id, c.ok)
		}
	}
}

func TestEnforcePosterCacheLimitEvictsOldest(t *testing.T) {
	dir := usePosterDir(t)

	base := time.Now().Add(-time.Hour)
	var paths []string
	for i := 0; i < 5; i++ {
		serverDir := filepath.Join(dir, fmt.Sprintf("%016d", i%2))
		if err := os.MkdirAll(serverDir, 0755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(serverDir, fmt.Sprintf("%d.jpg", i))
		if err := os.WriteFile(path, make([]byte, 10), 0644); err != nil {
			t.Fatal(err)
		}
		modTime := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(path, modTime, modTime); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	// In-progress temp files are not posters and must be left alone.
	tmpPath := filepath.Join(dir, fmt.Sprintf("%016d", 0), "9.jpg.tmp-123")
	if err := os.WriteFile(tmpPath, make([]byte, 10), 0644); err != nil {
		t.Fatal(err)
	}

	exists := func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	}

	// Entry cap: keep the 3 newest.
	if err := enforcePosterCacheLimit(3, 1<<20); err != nil {
		t.Fatal(err)
	}
	for i, path := range paths {
		if want := i >= 2; exists(path) != want {
			t.Errorf("after entry cap, poster %d exists=%v, want %v", i, !want, want)
		}
	}

	// Byte cap: 15 bytes leaves room for only the newest 10-byte poster.
	if err := enforcePosterCacheLimit(100, 15); err != nil {
		t.Fatal(err)
	}
	for i, path := range paths {
		if want := i == 4; exists(path) != want {
			t.Errorf("after byte cap, poster %d exists=%v, want %v", i, !want, want)
		}
	}

	if !exists(tmpPath) {
		t.Error("temp file was evicted")
	}

	// Under both limits: nothing more is removed.
	if err := enforcePosterCacheLimit(100, 1<<20); err != nil {
		t.Fatal(err)
	}
	if !exists(paths[4]) {
		t.Error("newest poster was evicted while under the limits")
	}
}
