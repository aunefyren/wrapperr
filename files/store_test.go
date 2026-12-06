package files

import (
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/models"
)

// useTempConfigDir points every store at a temporary directory for one test.
func useTempConfigDir(t *testing.T) {
	t.Helper()
	if err := SetConfigDir(t.TempDir()); err != nil {
		t.Fatalf("SetConfigDir: %v", err)
	}
	t.Cleanup(func() { SetConfigDir("./config") })
}

// Parallel statistics requests each read and rewrite users.json. Before the
// lock and atomic write, most of them failed on a half-written file and the
// rest overwrote each other's visits.
func TestUpdateUsersConcurrent(t *testing.T) {
	useTempConfigDir(t)

	if err := SaveUsers([]models.WrapperrUser{{UserID: 1, User: "kari"}}); err != nil {
		t.Fatalf("SaveUsers: %v", err)
	}

	const writers = 40
	var wg sync.WaitGroup
	for i := 0; i < writers; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			err := UpdateUsers(func(users []models.WrapperrUser) ([]models.WrapperrUser, error) {
				users[0].Wrappings = append(users[0].Wrappings, models.WrapperrHistoryEntry{Date: time.Now(), IP: "192.0.2.1"})
				return users, nil
			})
			if err != nil {
				t.Errorf("UpdateUsers: %v", err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := GetUsers(); err != nil {
				t.Errorf("GetUsers during writes: %v", err)
			}
		}()
	}
	wg.Wait()

	users, err := GetUsers()
	if err != nil {
		t.Fatalf("GetUsers: %v", err)
	}
	if got := len(users[0].Wrappings); got != writers {
		t.Fatalf("got %d visits, want %d: concurrent updates were lost", got, writers)
	}
}

func TestUpdateUsersErrorSavesNothing(t *testing.T) {
	useTempConfigDir(t)

	if err := SaveUsers([]models.WrapperrUser{{UserID: 1, User: "kari"}}); err != nil {
		t.Fatalf("SaveUsers: %v", err)
	}
	failure := errors.New("no")
	err := UpdateUsers(func(users []models.WrapperrUser) ([]models.WrapperrUser, error) {
		return nil, failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("got %v, want the update's error", err)
	}
	users, _ := GetUsers()
	if len(users) != 1 {
		t.Fatalf("users changed after a failed update: %+v", users)
	}
}

// A statistics request that loaded the cache before it was cleared (after an
// admin ignored a user) must not write the old data back.
func TestCacheSaveIsDroppedAfterClear(t *testing.T) {
	useTempConfigDir(t)

	old := []models.WrapperrDay{{Date: "2026-01-01", DataComplete: true}}
	if err := SaveCache(&old); err != nil {
		t.Fatalf("SaveCache: %v", err)
	}

	snapshot, err := GetCacheSnapshot()
	if err != nil {
		t.Fatalf("GetCacheSnapshot: %v", err)
	}
	if err := ClearCache(); err != nil {
		t.Fatalf("ClearCache: %v", err)
	}

	saved, err := SaveCacheSnapshot(snapshot, snapshot.Days)
	if err != nil {
		t.Fatalf("SaveCacheSnapshot: %v", err)
	}
	if saved {
		t.Fatal("a save from before the clear was written")
	}
	if days, _ := GetCache(); len(days) != 0 {
		t.Fatalf("cache holds %d days after the clear, want 0", len(days))
	}

	// A request that started after the clear saves normally.
	fresh, err := GetCacheSnapshot()
	if err != nil {
		t.Fatalf("GetCacheSnapshot: %v", err)
	}
	saved, err = SaveCacheSnapshot(fresh, old)
	if err != nil || !saved {
		t.Fatalf("save after the clear: saved=%v err=%v", saved, err)
	}
	if days, _ := GetCache(); len(days) != 1 {
		t.Fatalf("cache holds %d days, want 1", len(days))
	}
}

// Changing the admin password rotates the private key to end every session.
// A config save running at the same time used to write the old key back.
func TestUpdatePrivateKeyIsNotUndoneByConcurrentUpdates(t *testing.T) {
	useTempConfigDir(t)

	seed := models.WrapperrConfig{
		WrapperrVersion: "{{RELEASE_TAG}}",
		Timezone:        "Europe/Paris",
		WrappedStart:    1,
		WrappedEnd:      2,
		PrivateKey:      "0123456789012345678901234567890123456789",
		TautulliConfig: []models.TautulliConfig{{
			TautulliApiKey: "fake-api-key",
			TautulliIP:     "10.0.0.1",
			TautulliLength: 5000,
			TautulliPort:   80,
		}},
	}
	if err := SaveConfig(seed); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				_, err := UpdateConfig(func(config *models.WrapperrConfig) error {
					config.ApplicationName = "writer " + strconv.Itoa(g) + "-" + strconv.Itoa(i)
					return nil
				})
				if err != nil {
					t.Errorf("UpdateConfig: %v", err)
					return
				}
			}
		}(g)
	}

	var newKey string
	for i := 0; i < 20; i++ {
		key, err := UpdatePrivateKey()
		if err != nil {
			t.Fatalf("UpdatePrivateKey: %v", err)
		}
		newKey = key
	}
	close(stop)
	wg.Wait()

	config, err := GetConfig()
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if config.PrivateKey != newKey {
		t.Fatalf("private key %q was replaced by a concurrent save, want %q", config.PrivateKey, newKey)
	}
}

func TestAdminConfigConcurrentReadWrite(t *testing.T) {
	useTempConfigDir(t)

	if err := SaveAdminConfig(models.AdminConfig{AdminUsername: "admin", AdminPassword: "hash"}); err != nil {
		t.Fatalf("SaveAdminConfig: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			err := UpdateAdminConfig(func(config *models.AdminConfig) error {
				config.AdminMFASecret = strconv.Itoa(i)
				return nil
			})
			if err != nil {
				t.Errorf("UpdateAdminConfig: %v", err)
			}
		}(i)
		go func() {
			defer wg.Done()
			admin, _, err := GetAdminState()
			if err != nil {
				t.Errorf("GetAdminState during writes: %v", err)
			} else if !admin {
				t.Error("admin seen as not configured during writes")
			}
		}()
	}
	wg.Wait()
}

func TestClaimAdminOnlyOnce(t *testing.T) {
	useTempConfigDir(t)

	var wg sync.WaitGroup
	var mu sync.Mutex
	claimed := 0
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := ClaimAdmin(models.AdminConfig{AdminUsername: "admin" + strconv.Itoa(i), AdminPassword: "hash"})
			if err == nil {
				mu.Lock()
				claimed++
				mu.Unlock()
			} else if !errors.Is(err, ErrAdminAlreadyConfigured) {
				t.Errorf("ClaimAdmin: %v", err)
			}
		}(i)
	}
	wg.Wait()

	if claimed != 1 {
		t.Fatalf("%d requests claimed the server, want 1", claimed)
	}
}
