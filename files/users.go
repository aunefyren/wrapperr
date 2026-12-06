package files

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/aunefyren/wrapperr/models"
)

var usersPath, _ = filepath.Abs("./config/users.json")

// usersMutex guards users.json. Every statistics request syncs the users and
// records a visit, so without it parallel requests read half-written files
// and overwrite each other's changes, such as an admin ignoring a user.
var usersMutex sync.Mutex

// Saves the given users struct as users.json, replacing what is there. Use
// UpdateUsers to change the stored users.
func SaveUsers(users []models.WrapperrUser) error {
	usersMutex.Lock()
	defer usersMutex.Unlock()
	return writeUsersLocked(users)
}

// GetUsers returns the stored users, sorted by user ID. users.json is created
// when it does not exist.
func GetUsers() ([]models.WrapperrUser, error) {
	usersMutex.Lock()
	defer usersMutex.Unlock()
	return readUsersLocked()
}

// UpdateUsers reads the stored users, passes them to update and saves what it
// returns, holding the lock throughout. If update returns an error nothing is
// saved and the error is returned.
func UpdateUsers(update func(users []models.WrapperrUser) ([]models.WrapperrUser, error)) error {
	usersMutex.Lock()
	defer usersMutex.Unlock()

	users, err := readUsersLocked()
	if err != nil {
		return err
	}
	users, err = update(users)
	if err != nil {
		return err
	}
	return writeUsersLocked(users)
}

func writeUsersLocked(users []models.WrapperrUser) error {
	file, err := json.MarshalIndent(users, "", "	")
	if err != nil {
		return err
	}
	return writeFileAtomic(usersPath, file)
}

func readUsersLocked() ([]models.WrapperrUser, error) {
	users := []models.WrapperrUser{}

	file, err := os.ReadFile(usersPath)
	if errors.Is(err, os.ErrNotExist) {
		log.Println("Users file does not exist. Creating.")
		if err := writeUsersLocked(nil); err != nil {
			return users, err
		}
		return users, nil
	} else if err != nil {
		return users, err
	}

	if err := json.Unmarshal(file, &users); err != nil {
		return []models.WrapperrUser{}, err
	}
	if users == nil {
		users = []models.WrapperrUser{}
	}

	sort.Slice(users, func(i, j int) bool {
		return users[i].UserID < users[j].UserID
	})

	return users, nil
}
