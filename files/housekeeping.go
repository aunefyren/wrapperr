package files

import (
	"log"
	"path/filepath"
	"time"
)

// housekeepingInterval is how often expired share links and posters are removed.
const housekeepingInterval = 24 * time.Hour

// StartHousekeeping removes expired share links and posters, and stale
// temporary files, now and then once a day, in the background. Share links
// stop working after seven days but their files used to stay on disk for good.
func StartHousekeeping() {
	go func() {
		for {
			RunHousekeeping()
			time.Sleep(housekeepingInterval)
		}
	}()
}

// RunHousekeeping does one round of cleanup. The config is read each time so
// a changed poster cache age applies without a restart.
func RunHousekeeping() {
	CleanOldShareableLinks()

	// Temporary files left behind by a crash or a failed write.
	for _, dir := range []struct {
		path      string
		recursive bool
	}{
		{filepath.Dir(config_path), false},
		{link_path, false},
		{posters_base_path, true},
	} {
		if err := RemoveStaleTempFiles(dir.path, dir.recursive); err != nil {
			log.Println("[Housekeeping] Failed to remove temporary files in " + dir.path + ". Error: " + err.Error())
		}
	}

	config, err := GetConfig()
	if err != nil {
		log.Println("[Housekeeping] Failed to load config. Error: " + err.Error())
		return
	}
	if config.WrapperrCustomize.EnablePosters {
		if err := CleanExpiredPosters(config.WrapperrCustomize.PosterCacheMaxAgeDays); err != nil {
			log.Println("[Housekeeping] Failed to clean posters. Error: " + err.Error())
		}
	}
}
