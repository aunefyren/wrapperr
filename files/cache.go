package files

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/aunefyren/wrapperr/models"
)

var cache_path, _ = filepath.Abs("./config/cache.json")

// cacheMutex guards cache.json and cacheEpoch.
//
// cacheEpoch counts how often the cache was cleared. A statistics request can
// take minutes, and it loads the cache at the start and saves it at the end.
// If an admin clears the cache in between (after ignoring a user, say), the
// save would write the old data back, including the ignored user's plays. So
// a request remembers the epoch it loaded and its save is dropped when the
// cache was cleared since.
var (
	cacheMutex sync.Mutex
	cacheEpoch uint64
)

// CacheSnapshot is the cache as loaded by GetCacheSnapshot, with the epoch to
// pass back to SaveCacheSnapshot.
type CacheSnapshot struct {
	Days  []models.WrapperrDay
	epoch uint64
}

// GetCacheSnapshot loads the cache. cache.json is created when it does not exist.
func GetCacheSnapshot() (CacheSnapshot, error) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	days, err := readCacheLocked()
	if err != nil {
		return CacheSnapshot{}, err
	}
	return CacheSnapshot{Days: days, epoch: cacheEpoch}, nil
}

// SaveCacheSnapshot saves days as the cache, unless the cache was cleared
// after the snapshot was loaded. It reports whether it saved.
func SaveCacheSnapshot(snapshot CacheSnapshot, days []models.WrapperrDay) (bool, error) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	if snapshot.epoch != cacheEpoch {
		return false, nil
	}
	return true, writeCacheLocked(days)
}

// GetCache returns the cached days.
func GetCache() ([]models.WrapperrDay, error) {
	snapshot, err := GetCacheSnapshot()
	return snapshot.Days, err
}

// SaveCache replaces the cache with the given days, whenever it was loaded.
// Statistics requests use SaveCacheSnapshot instead.
func SaveCache(cache *[]models.WrapperrDay) error {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()
	return writeCacheLocked(*cache)
}

// ClearCache empties the cache. Saves from requests that loaded the cache
// before this are dropped (see cacheEpoch).
func ClearCache() error {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	cacheEpoch++
	return writeCacheLocked([]models.WrapperrDay{})
}

func writeCacheLocked(days []models.WrapperrDay) error {
	file, err := json.MarshalIndent(days, "", "	")
	if err != nil {
		return err
	}
	return writeFileAtomic(cache_path, file)
}

func readCacheLocked() ([]models.WrapperrDay, error) {
	file, err := os.ReadFile(cache_path)
	if errors.Is(err, os.ErrNotExist) {
		log.Println("Cache file does not exist. Creating.")
		if err := writeCacheLocked([]models.WrapperrDay{}); err != nil {
			return nil, err
		}
		return []models.WrapperrDay{}, nil
	} else if err != nil {
		return nil, err
	}

	var cache []models.WrapperrDay
	if err := json.Unmarshal(file, &cache); err != nil {
		return nil, err
	}
	return cache, nil
}
