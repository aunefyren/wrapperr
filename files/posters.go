package files

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/utilities"
)

var posters_base_path, _ = filepath.Abs("./config/posters")

// maxPosterBytes is the largest poster image Wrapperr stores.
const maxPosterBytes = 10 << 20

var (
	serverHashCache   = make(map[string]string)
	serverHashCacheMu sync.RWMutex
)

// GetTautulliServerHash generates a unique hash from Tautulli server config.
// This prevents rating_key collisions between different servers. Results are
// memoized since this is called frequently across the statistics/poster pipeline.
func GetTautulliServerHash(config models.TautulliConfig) string {
	protocol := "http"
	if config.TautulliHttps {
		protocol = "https"
	}
	serverString := fmt.Sprintf("%s://%s:%d%s",
		protocol, config.TautulliIP, config.TautulliPort, config.TautulliRoot)

	serverHashCacheMu.RLock()
	cached, ok := serverHashCache[serverString]
	serverHashCacheMu.RUnlock()
	if ok {
		return cached
	}

	hash := sha256.Sum256([]byte(serverString))
	result := hex.EncodeToString(hash[:])[:16] // Use first 16 chars for brevity

	serverHashCacheMu.Lock()
	serverHashCache[serverString] = result
	serverHashCacheMu.Unlock()

	return result
}

// InitializePosterDirectories creates poster directory structure
// Called on application startup if EnablePosters is true
func InitializePosterDirectories(config models.WrapperrConfig) error {
	// Create base posters directory
	if err := os.MkdirAll(posters_base_path, 0755); err != nil {
		return fmt.Errorf("failed to create posters directory: %w", err)
	}

	// Create subdirectory for each Tautulli server
	for _, tautulliConfig := range config.TautulliConfig {
		serverHash := GetTautulliServerHash(tautulliConfig)
		serverPath := filepath.Join(posters_base_path, serverHash)

		if err := os.MkdirAll(serverPath, 0755); err != nil {
			return fmt.Errorf("failed to create poster directory for server %s: %w",
				tautulliConfig.TautulliName, err)
		}

		log.Printf("[Posters] Initialized directory for server '%s': %s",
			tautulliConfig.TautulliName, serverHash)
	}

	return nil
}

// DownloadPoster downloads a single poster from Tautulli's pms_image_proxy endpoint
func DownloadPoster(tautulliConfig models.TautulliConfig, thumbPath string, ratingKey int) (string, error) {
	filename, err := posterFileName(thumbPath)
	if err != nil {
		return "", err
	}

	// Build Tautulli base URL
	urlString, err := utilities.BuildURL(
		tautulliConfig.TautulliPort,
		tautulliConfig.TautulliIP,
		tautulliConfig.TautulliHttps,
		tautulliConfig.TautulliRoot,
	)
	if err != nil {
		return "", fmt.Errorf("failed to build URL: %w", err)
	}

	baseURL, err := url.Parse(urlString)
	if err != nil {
		return "", fmt.Errorf("failed to parse URL: %w", err)
	}

	// Tautulli pms_image_proxy endpoint
	// Reference: https://github.com/Tautulli/Tautulli/wiki/Tautulli-API-Reference#pms_image_proxy
	// Parameters are escaped by net/url so no value can inject additional
	// parameters or alter the request target.
	posterURL := baseURL.JoinPath("api", "v2")
	posterURL.RawQuery = url.Values{
		"apikey": {tautulliConfig.TautulliApiKey},
		"cmd":    {"pms_image_proxy"},
		"img":    {thumbPath},
		"width":  {"300"},
		"height": {"450"},
	}.Encode()

	// Create HTTP request
	req, err := http.NewRequest("GET", posterURL.String(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Execute request with timeout. Redirects are not followed, so the Tautulli
	// host cannot bounce the request (and the API key with it) elsewhere.
	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to download poster: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("received non-200 status: %d", resp.StatusCode)
	}

	// Generate the path
	serverHash := GetTautulliServerHash(tautulliConfig)
	serverDir := filepath.Join(posters_base_path, serverHash)
	posterPath := filepath.Join(serverDir, filename)

	// Ensure directory exists
	if err := os.MkdirAll(serverDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// Write to a temp file first, then atomically rename into place. This prevents
	// the serve endpoint from reading a partially written (torn / 0-byte) image
	// when a download races a request for the same poster.
	tmpFile, err := os.CreateTemp(serverDir, filename+".tmp-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()

	// A poster is a few dozen KB. Cap the size so a misbehaving Tautulli
	// cannot fill the disk with one response.
	written, err := io.Copy(tmpFile, io.LimitReader(resp.Body, maxPosterBytes+1))
	if err == nil && written > maxPosterBytes {
		err = fmt.Errorf("poster is larger than %d bytes", maxPosterBytes)
	}
	if err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return "", fmt.Errorf("failed to save poster: %w", err)
	}

	if err = tmpFile.Close(); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("failed to finalize poster: %w", err)
	}

	if err = os.Rename(tmpPath, posterPath); err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("failed to move poster into place: %w", err)
	}

	log.Printf("[Posters] Downloaded poster for rating_key %d (server: %s)", ratingKey, tautulliConfig.TautulliName)
	return posterPath, nil
}

// posterFileName names the cached file after the image itself: the metadata ID
// in the thumb path. Naming it after the rating key let two images share one
// file, since a show's own poster and the season or episode thumb used by its
// longest-episode card both belong to the show's rating key.
func posterFileName(thumbPath string) (string, error) {
	id, ok := thumbMetadataID(thumbPath)
	if !ok {
		return "", errors.New("invalid thumb path")
	}
	return fmt.Sprintf("%d.jpg", id), nil
}

// PosterExists checks if the poster for a thumb path exists and is not expired
func PosterExists(tautulliConfig models.TautulliConfig, thumbPath string, maxAgeDays int) (bool, string) {
	filename, err := posterFileName(thumbPath)
	if err != nil {
		return false, ""
	}
	serverHash := GetTautulliServerHash(tautulliConfig)
	posterPath := filepath.Join(posters_base_path, serverHash, filename)

	info, err := os.Stat(posterPath)
	if err != nil {
		return false, ""
	}

	// Check if file is too old
	if maxAgeDays > 0 {
		ageThreshold := time.Now().AddDate(0, 0, -maxAgeDays)
		if info.ModTime().Before(ageThreshold) {
			log.Printf("[Posters] Poster expired for %s (age: %v)", filename, time.Since(info.ModTime()))
			return false, posterPath // Exists but expired
		}
	}

	return true, posterPath
}

// addPosterRef adds a single poster reference to the dedup map if all required
// fields are present.
func addPosterRef(posterMap map[string]PosterReference, hash string, ratingKey int, thumb string) {
	if thumb == "" || ratingKey == 0 || hash == "" {
		return
	}
	// The thumb path is part of the key: the same rating key can appear with
	// different thumbs (a show in the top lists and as the longest episode), and
	// the download endpoint only accepts exact references that were registered.
	key := fmt.Sprintf("%s_%d_%s", hash, ratingKey, thumb)
	posterMap[key] = PosterReference{
		ServerHash: hash,
		RatingKey:  ratingKey,
		ThumbPath:  thumb,
	}
}

// addEntriesToPosterMap adds all valid entries in a slice to the dedup map.
func addEntriesToPosterMap(posterMap map[string]PosterReference, entries []models.TautulliEntry) {
	for _, entry := range entries {
		addPosterRef(posterMap, entry.TautulliServerHash, entry.RatingKey, entry.Thumb)
	}
}

// CleanExpiredPosters removes posters older than maxAgeDays
// Can be called manually via admin endpoint
func CleanExpiredPosters(maxAgeDays int) error {
	if maxAgeDays <= 0 {
		return nil
	}

	posterCacheLimitMu.Lock()
	defer posterCacheLimitMu.Unlock()

	ageThreshold := time.Now().AddDate(0, 0, -maxAgeDays)
	removedCount := 0

	err := filepath.Walk(posters_base_path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if path == posters_base_path && os.IsNotExist(err) {
				return nil // nothing cached yet
			}
			return err
		}

		if !info.IsDir() && strings.HasSuffix(info.Name(), ".jpg") {
			if info.ModTime().Before(ageThreshold) {
				log.Printf("[Posters] Removing expired poster: %s", path)
				if err := os.Remove(path); err != nil {
					return err
				}
				removedCount++
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to clean posters: %w", err)
	}

	log.Printf("[Posters] Cleanup complete: removed %d expired posters", removedCount)
	return nil
}

// GetPosterPath returns the absolute path to a poster file
// Used by the API endpoint to serve posters
func GetPosterPath(serverHash string, filename string) (string, error) {
	// Defense in depth: reduce each user-provided segment to its final path
	// element, discarding any directory or traversal components before joining.
	serverHash = filepath.Base(serverHash)
	filename = filepath.Base(filename)

	posterPath := filepath.Join(posters_base_path, serverHash, filename)

	// Security check - ensure path is within posters directory
	absPath, err := filepath.Abs(posterPath)
	if err != nil {
		return "", err
	}

	absBase, err := filepath.Abs(posters_base_path)
	if err != nil {
		return "", err
	}

	// Ensure the resolved path is strictly inside the posters directory.
	// Compare against the base with a trailing separator so a sibling like
	// "<base>-evil" cannot satisfy a naive prefix check.
	if absPath != absBase && !strings.HasPrefix(absPath, absBase+string(os.PathSeparator)) {
		return "", errors.New("invalid path: potential path traversal")
	}

	return absPath, nil
}

// PosterReference holds information needed to download a poster
type PosterReference struct {
	ServerHash string
	RatingKey  int
	ThumbPath  string
}

// The on-demand download endpoint is open to anonymous callers (share-link
// viewers have no session). So that it cannot be used to make Wrapperr fetch
// and store arbitrary images, it only accepts references the server itself
// built from Tautulli data for a statistics page or a share link being viewed.
// Those are the only references the web client ever sends back.
//
// Share link data comes from whoever created the link, so its references are
// kept in a separate, smaller set: flooding it cannot push out the references
// registered for statistics pages.
var (
	knownPosterRefs  = newPosterRefSet(100000)
	sharedPosterRefs = newPosterRefSet(5000)
)

// posterRefSet is a bounded set of poster references. When the current
// generation is full it becomes the previous one and a new generation starts,
// so recently registered references stay known while old ones age out.
type posterRefSet struct {
	mu       sync.RWMutex
	limit    int
	current  map[PosterReference]struct{}
	previous map[PosterReference]struct{}
}

func newPosterRefSet(limit int) *posterRefSet {
	return &posterRefSet{limit: limit, current: make(map[PosterReference]struct{})}
}

func (set *posterRefSet) add(ref PosterReference) {
	set.mu.Lock()
	defer set.mu.Unlock()
	if _, ok := set.current[ref]; ok {
		return
	}
	if len(set.current) >= set.limit {
		set.previous = set.current
		set.current = make(map[PosterReference]struct{})
	}
	set.current[ref] = struct{}{}
}

func (set *posterRefSet) has(ref PosterReference) bool {
	set.mu.RLock()
	defer set.mu.RUnlock()
	if _, ok := set.current[ref]; ok {
		return true
	}
	_, ok := set.previous[ref]
	return ok
}

// registerPosterReference records a server-produced poster reference so the
// download endpoint may fetch it later.
func registerPosterReference(ref PosterReference) {
	knownPosterRefs.add(ref)
}

// thumbMetadataID returns the metadata ID from a thumb path of the form
// /library/metadata/<id>/thumb or /library/metadata/<id>/thumb/<timestamp>.
func thumbMetadataID(thumbPath string) (int, bool) {
	rest, found := strings.CutPrefix(thumbPath, "/library/metadata/")
	if !found {
		return 0, false
	}
	parts := strings.Split(rest, "/")
	if len(parts) < 2 || len(parts) > 3 || parts[1] != "thumb" {
		return 0, false
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// RegisterSharedPosterReferences allows the download endpoint to fetch the
// posters of a share link being viewed, so they still load after a restart.
// The cached file is named after the thumb's own metadata ID, so a reference
// can only ever store an image under that image's name; any valid Tautulli
// thumb path is accepted.
func RegisterSharedPosterReferences(reply models.WrapperrStatisticsReply) {
	refs := ExtractUserPosterReferences(reply)
	refs = append(refs, ExtractYearPosterReferences(reply)...)
	for _, ref := range refs {
		if _, ok := thumbMetadataID(ref.ThumbPath); ok {
			sharedPosterRefs.add(ref)
		}
	}
}

// IsSharedPosterReference reports whether the reference was registered for a
// share link being viewed (RegisterSharedPosterReferences).
func IsSharedPosterReference(ref PosterReference) bool {
	return sharedPosterRefs.has(ref)
}

// IsKnownPosterReference reports whether the exact server hash, rating key and
// thumb path combination was registered for a statistics page or share link.
func IsKnownPosterReference(ref PosterReference) bool {
	return knownPosterRefs.has(ref) || sharedPosterRefs.has(ref)
}

// Limits on the poster cache. The cache is checked every
// posterCacheCheckInterval downloads, and when it is past either limit the
// oldest posters are removed until it is back under both.
const (
	posterCacheMaxFiles = 5000
	posterCacheMaxBytes = 500 << 20 // 500 MiB

	posterCacheCheckInterval = 20
)

var (
	posterCacheLimitMu        sync.Mutex
	posterDownloadsSinceCheck atomic.Int64
)

// enforcePosterCacheLimit removes the oldest cached posters (by modification
// time) until the cache holds at most maxFiles posters and maxBytes bytes.
func enforcePosterCacheLimit(maxFiles int, maxBytes int64) error {
	posterCacheLimitMu.Lock()
	defer posterCacheLimitMu.Unlock()

	type cachedPoster struct {
		path    string
		size    int64
		modTime time.Time
	}

	var posters []cachedPoster
	var totalBytes int64

	err := filepath.Walk(posters_base_path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".jpg") {
			posters = append(posters, cachedPoster{path: path, size: info.Size(), modTime: info.ModTime()})
			totalBytes += info.Size()
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to scan poster cache: %w", err)
	}

	if len(posters) <= maxFiles && totalBytes <= maxBytes {
		return nil
	}

	sort.Slice(posters, func(i, j int) bool {
		return posters[i].modTime.Before(posters[j].modTime)
	})

	removedCount := 0
	for _, poster := range posters {
		if len(posters)-removedCount <= maxFiles && totalBytes <= maxBytes {
			break
		}
		if err := os.Remove(poster.path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to evict poster: %w", err)
		}
		totalBytes -= poster.size
		removedCount++
	}

	log.Printf("[Posters] Cache limit reached: evicted %d oldest posters", removedCount)
	return nil
}

// ExtractUserPosterReferences extracts all unique poster references from the
// user-specific portion of the statistics (top lists + special cards).
func ExtractUserPosterReferences(reply models.WrapperrStatisticsReply) []PosterReference {
	posterMap := make(map[string]PosterReference) // Use map to deduplicate

	// User movie and show top lists
	addEntriesToPosterMap(posterMap, reply.User.UserMovies.Data.MoviesDuration)
	addEntriesToPosterMap(posterMap, reply.User.UserMovies.Data.MoviesPlays)
	addEntriesToPosterMap(posterMap, reply.User.UserShows.Data.ShowsDuration)
	addEntriesToPosterMap(posterMap, reply.User.UserShows.Data.ShowsPlays)

	// Special cards
	oldest := reply.User.UserMovies.Data.UserMovieOldest
	addPosterRef(posterMap, oldest.TautulliServerHash, oldest.RatingKey, oldest.Thumb)

	paused := reply.User.UserMovies.Data.UserMovieMostPaused
	addPosterRef(posterMap, paused.TautulliServerHash, paused.RatingKey, paused.Thumb)

	longest := reply.User.UserShows.Data.EpisodeDurationLongest
	addPosterRef(posterMap, longest.TautulliServerHash, longest.RatingKey, longest.Thumb)

	// Note: Show Buddy uses ShowsDuration[0] which is already extracted above

	return posterMapToSlice(posterMap)
}

// ExtractYearPosterReferences extracts unique poster references from the
// server-wide ("year") top lists shared across all users.
func ExtractYearPosterReferences(reply models.WrapperrStatisticsReply) []PosterReference {
	posterMap := make(map[string]PosterReference)

	addEntriesToPosterMap(posterMap, reply.YearStats.YearMovies.Data.MoviesDuration)
	addEntriesToPosterMap(posterMap, reply.YearStats.YearMovies.Data.MoviesPlays)
	addEntriesToPosterMap(posterMap, reply.YearStats.YearShows.Data.ShowsDuration)
	addEntriesToPosterMap(posterMap, reply.YearStats.YearShows.Data.ShowsPlays)

	return posterMapToSlice(posterMap)
}

// posterMapToSlice flattens a dedup map into a slice.
func posterMapToSlice(posterMap map[string]PosterReference) []PosterReference {
	posters := make([]PosterReference, 0, len(posterMap))
	for _, ref := range posterMap {
		posters = append(posters, ref)
	}
	return posters
}

// ClearPosterCache removes all cached posters by deleting the entire posters directory
func ClearPosterCache() error {
	log.Println("[Posters] Starting poster cache clearing...")

	posterCacheLimitMu.Lock()
	defer posterCacheLimitMu.Unlock()

	// Check if directory exists
	if _, err := os.Stat(posters_base_path); os.IsNotExist(err) {
		log.Println("[Posters] Poster cache directory does not exist, nothing to clear")
		return nil
	}

	// Remove all contents
	err := os.RemoveAll(posters_base_path)
	if err != nil {
		return fmt.Errorf("failed to clear poster cache: %w", err)
	}

	// Recreate the base directory
	err = os.MkdirAll(posters_base_path, 0755)
	if err != nil {
		return fmt.Errorf("failed to recreate poster cache directory: %w", err)
	}

	log.Println("[Posters] Poster cache cleared successfully")
	return nil
}

// Bounded, app-lifetime background download queue. Poster downloads are fire-and-forget:
// callers enqueue references and return immediately, while a fixed number of workers
// perform the actual downloads. In-flight keys are deduplicated so the same poster is
// never downloaded concurrently, and a full queue drops work rather than growing
// unbounded (it will simply be re-requested on a later page load).
const (
	posterQueueWorkers = 3
	posterQueueBuffer  = 2048
)

type posterJob struct {
	config     models.TautulliConfig
	ref        PosterReference
	maxAgeDays int
}

var (
	posterQueue      chan posterJob
	posterQueueOnce  sync.Once
	posterInflight   = make(map[string]struct{})
	posterInflightMu sync.Mutex
)

// startPosterQueue lazily initializes the worker pool on first use.
func startPosterQueue() {
	posterQueueOnce.Do(func() {
		posterQueue = make(chan posterJob, posterQueueBuffer)
		for w := 0; w < posterQueueWorkers; w++ {
			go posterQueueWorker()
		}
	})
}

func posterQueueWorker() {
	for job := range posterQueue {
		key := posterJobKey(job.ref)

		exists, _ := PosterExists(job.config, job.ref.ThumbPath, job.maxAgeDays)
		if !exists {
			if _, err := DownloadPoster(job.config, job.ref.ThumbPath, job.ref.RatingKey); err != nil {
				log.Printf("[Posters] Failed to download poster for rating_key %d: %v", job.ref.RatingKey, err)
			} else {
				// Walking the cache is not free, so only check it every few downloads.
				if posterDownloadsSinceCheck.Add(1)%posterCacheCheckInterval == 1 {
					if err := enforcePosterCacheLimit(posterCacheMaxFiles, posterCacheMaxBytes); err != nil {
						log.Printf("[Posters] Failed to enforce poster cache limit: %v", err)
					}
				}
				// Light rate limiting between actual downloads to avoid hammering Tautulli.
				time.Sleep(100 * time.Millisecond)
			}
		}

		posterInflightMu.Lock()
		delete(posterInflight, key)
		posterInflightMu.Unlock()
	}
}

// posterJobKey identifies a download by the file it writes.
func posterJobKey(ref PosterReference) string {
	filename, _ := posterFileName(ref.ThumbPath)
	return ref.ServerHash + "_" + filename
}

// EnqueuePoster schedules a single poster download. Non-blocking: it returns
// immediately and silently skips posters already cached, already queued, or when
// the queue is full.
func EnqueuePoster(config models.TautulliConfig, ref PosterReference, maxAgeDays int) {
	if ref.ServerHash == "" || ref.RatingKey == 0 {
		return
	}
	if _, ok := thumbMetadataID(ref.ThumbPath); !ok {
		return
	}

	startPosterQueue()

	key := posterJobKey(ref)

	posterInflightMu.Lock()
	if _, busy := posterInflight[key]; busy {
		posterInflightMu.Unlock()
		return
	}
	posterInflight[key] = struct{}{}
	posterInflightMu.Unlock()

	select {
	case posterQueue <- posterJob{config: config, ref: ref, maxAgeDays: maxAgeDays}:
	default:
		// Queue is full - drop the job and clear the in-flight marker so it can
		// be retried on a future request.
		posterInflightMu.Lock()
		delete(posterInflight, key)
		posterInflightMu.Unlock()
		log.Printf("[Posters] Queue full, dropped poster job for rating_key %d", ref.RatingKey)
	}
}

// EnqueuePosters schedules downloads for a batch of references, resolving each to
// its Tautulli server config, and lets the download endpoint fetch them.
// Non-blocking.
func EnqueuePosters(posterRefs []PosterReference, tautulliConfigs []models.TautulliConfig, maxAgeDays int) {
	enqueueForServers(posterRefs, tautulliConfigs, maxAgeDays, registerPosterReference)
}

// EnqueueSharedPosters schedules downloads for the posters of a share link
// being viewed. Posters already cached are skipped by the worker. Viewers of
// a share link often have no session, and with Plex Auth the download
// endpoint refuses them, so the server fetches the link's posters itself.
// Non-blocking.
func EnqueueSharedPosters(reply models.WrapperrStatisticsReply, tautulliConfigs []models.TautulliConfig, maxAgeDays int) {
	refs := ExtractUserPosterReferences(reply)
	refs = append(refs, ExtractYearPosterReferences(reply)...)
	enqueueForServers(refs, tautulliConfigs, maxAgeDays, nil)
}

// enqueueForServers queues each reference with the config of its Tautulli
// server, calling register (if set) for every reference it queues.
func enqueueForServers(posterRefs []PosterReference, tautulliConfigs []models.TautulliConfig, maxAgeDays int, register func(PosterReference)) {
	if len(posterRefs) == 0 {
		return
	}

	serverConfigMap := make(map[string]models.TautulliConfig)
	for _, config := range tautulliConfigs {
		serverConfigMap[GetTautulliServerHash(config)] = config
	}

	for _, ref := range posterRefs {
		config, found := serverConfigMap[ref.ServerHash]
		if !found {
			log.Printf("[Posters] Warning: Could not find Tautulli config for hash %s", ref.ServerHash)
			continue
		}
		if register != nil {
			register(ref)
		}
		EnqueuePoster(config, ref, maxAgeDays)
	}
}
