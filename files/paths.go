package files

import (
	"path/filepath"
)

// SetConfigDir points every file Wrapperr persists (config.json, admin.json,
// cache.json, users.json, links, posters, the log and the TLS files) at dir
// instead of ./config, and drops the in-memory config so it is read from the
// new location. It is meant for tests and must be called before any request is
// served.
func SetConfigDir(dir string) error {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}

	configMutex.Lock()
	defer configMutex.Unlock()

	config_path = filepath.Join(absDir, "config.json")
	certPath = filepath.Join(absDir, "cert.pem")
	certKeyPath = filepath.Join(absDir, "key.pem")
	admin_config_path = filepath.Join(absDir, "admin.json")
	cache_path = filepath.Join(absDir, "cache.json")
	usersPath = filepath.Join(absDir, "users.json")
	link_path = filepath.Join(absDir, "links")
	log_path = filepath.Join(absDir, "wrapperr.log")
	posters_base_path = filepath.Join(absDir, "posters")
	configCache = nil

	return nil
}
