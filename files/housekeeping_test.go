package files

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/models"
)

func TestRunHousekeepingRemovesExpiredLinksAndPosters(t *testing.T) {
	dir := t.TempDir()
	if err := SetConfigDir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { SetConfigDir("./config") })

	config, err := GetConfig()
	if err != nil {
		t.Fatal(err)
	}
	config.WrapperrCustomize.EnablePosters = true
	config.WrapperrCustomize.PosterCacheMaxAgeDays = 30
	if err := SaveConfig(config); err != nil {
		t.Fatal(err)
	}

	today := time.Now().Format("2006-01-02")
	old := time.Now().AddDate(0, 0, -8).Format("2006-01-02")
	for hash, date := range map[string]string{"freshlink": today, "oldlink": old} {
		if err := SaveLink(&models.WrapperrShareLink{Date: date, Hash: hash}, false); err != nil {
			t.Fatal(err)
		}
	}

	posterDir := filepath.Join(dir, "posters", "abcdef0123456789")
	if err := os.MkdirAll(posterDir, 0755); err != nil {
		t.Fatal(err)
	}
	freshPoster := filepath.Join(posterDir, "1.jpg")
	oldPoster := filepath.Join(posterDir, "2.jpg")
	for _, path := range []string{freshPoster, oldPoster} {
		if err := os.WriteFile(path, []byte("img"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	longAgo := time.Now().AddDate(0, 0, -31)
	if err := os.Chtimes(oldPoster, longAgo, longAgo); err != nil {
		t.Fatal(err)
	}

	RunHousekeeping()

	exists := func(path string) bool { _, err := os.Stat(path); return err == nil }
	if !exists(filepath.Join(dir, "links", "freshlink.json")) {
		t.Error("a link that is still valid was removed")
	}
	if exists(filepath.Join(dir, "links", "oldlink.json")) {
		t.Error("an expired link was kept")
	}
	if !exists(freshPoster) {
		t.Error("a fresh poster was removed")
	}
	if exists(oldPoster) {
		t.Error("an expired poster was kept")
	}
}

func TestRunHousekeepingWithoutPosterDir(t *testing.T) {
	if err := SetConfigDir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { SetConfigDir("./config") })
	if err := CleanExpiredPosters(30); err != nil {
		t.Errorf("cleaning a missing poster cache: %v", err)
	}
}
