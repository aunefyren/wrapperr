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

var admin_config_path, _ = filepath.Abs("./config/admin.json")

// adminMutex guards admin.json. It is read on every authenticated request, so
// writes must never leave a half-written file, and two changes (a password
// update and an MFA change, say) must not overwrite each other.
var adminMutex sync.Mutex

// ErrAdminAlreadyConfigured is returned by ClaimAdmin when an admin exists.
var ErrAdminAlreadyConfigured = errors.New("Admin already configured.")

// Check if the config file has been configured for usage
func GetAdminState() (bool, bool, error) {
	adminConfig, err := GetAdminConfig()
	if err != nil {
		log.Println("Admin config state retrieval threw error.")
		return false, false, err
	}
	return adminConfigured(adminConfig), adminConfig.AdminMFASecret != "", nil
}

// adminConfigured reports whether the server has been claimed by an admin.
func adminConfigured(adminConfig models.AdminConfig) bool {
	return adminConfig.AdminUsername != "" && adminConfig.AdminPassword != ""
}

// Saves the given admin config struct as admin.json, replacing what is there.
// Use UpdateAdminConfig to change the stored admin.
func SaveAdminConfig(config models.AdminConfig) error {
	adminMutex.Lock()
	defer adminMutex.Unlock()
	return writeAdminLocked(config)
}

// Read the config file and return the file as an object. admin.json is
// created when it does not exist.
func GetAdminConfig() (models.AdminConfig, error) {
	adminMutex.Lock()
	defer adminMutex.Unlock()
	return readAdminLocked()
}

// UpdateAdminConfig applies update to the stored admin config and saves the
// result, holding the lock throughout. If update returns an error nothing is
// saved and the error is returned.
func UpdateAdminConfig(update func(config *models.AdminConfig) error) error {
	adminMutex.Lock()
	defer adminMutex.Unlock()

	adminConfig, err := readAdminLocked()
	if err != nil {
		return err
	}
	if err := update(&adminConfig); err != nil {
		return err
	}
	return writeAdminLocked(adminConfig)
}

// EndAdminSessions raises the admin session epoch, which ends every admin
// session on every device. It returns the new epoch.
func EndAdminSessions() (int, error) {
	epoch := 0
	err := UpdateAdminConfig(func(config *models.AdminConfig) error {
		config.SessionEpoch++
		epoch = config.SessionEpoch
		return nil
	})
	return epoch, err
}

// ClaimAdmin saves the first admin account. It returns
// ErrAdminAlreadyConfigured if an admin exists, so two parallel first-run
// requests cannot both create one.
func ClaimAdmin(config models.AdminConfig) error {
	return UpdateAdminConfig(func(current *models.AdminConfig) error {
		if adminConfigured(*current) {
			return ErrAdminAlreadyConfigured
		}
		*current = config
		// Epochs start at 1: an admin token without an epoch (from before
		// v3.4.0) is never valid.
		current.SessionEpoch = 1
		return nil
	})
}

func writeAdminLocked(config models.AdminConfig) error {
	file, err := json.MarshalIndent(config, "", "    ")
	if err != nil {
		return err
	}
	return writeFileAtomic(admin_config_path, file)
}

func readAdminLocked() (models.AdminConfig, error) {
	adminConfig := models.AdminConfig{}

	file, err := os.ReadFile(admin_config_path)
	if errors.Is(err, os.ErrNotExist) {
		log.Println("Admin config file does not exist. Creating.")
		return adminConfig, writeAdminLocked(adminConfig)
	} else if err != nil {
		log.Println("Admin config opening threw error. Error: " + err.Error())
		return adminConfig, err
	}

	if err := json.Unmarshal(file, &adminConfig); err != nil {
		log.Println("Admin config parsing threw error. Error: " + err.Error())
		return models.AdminConfig{}, err
	}

	// admin.json from before v3.4.0 has no session epoch, and the admin
	// tokens issued then carry none. Starting the epoch at 1 ends those
	// sessions once; they were kept where page scripts could read them.
	if adminConfigured(adminConfig) && adminConfig.SessionEpoch < 1 {
		adminConfig.SessionEpoch = 1
		if err := writeAdminLocked(adminConfig); err != nil {
			log.Println("Failed to save the admin session epoch. Error: " + err.Error())
			return models.AdminConfig{}, err
		}
		log.Println("Ended admin sessions from before the session epoch was introduced.")
	}
	return adminConfig, nil
}
