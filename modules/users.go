package modules

import (
	"errors"
	"log"
	"strconv"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/utilities"
)

// maxUserVisits is how many visits (time and IP address) are kept per user.
// Every statistics request adds one, and in search mode anyone can make that
// request for any user, so without a cap users.json grew without bound and
// kept IP addresses forever.
const maxUserVisits = 100

// UsersSaveUserEntry adds a user, or appends the given visits to the stored
// user with the same ID or user name. Only the latest maxUserVisits visits
// are kept.
func UsersSaveUserEntry(newUser models.WrapperrUser) error {
	err := files.UpdateUsers(func(users []models.WrapperrUser) ([]models.WrapperrUser, error) {
		userIndex := -1
		for index, user := range users {
			if user.UserID == newUser.UserID || user.User == newUser.User {
				userIndex = index
			}
		}

		if userIndex >= 0 {
			users[userIndex].Wrappings = latestVisits(append(users[userIndex].Wrappings, newUser.Wrappings...))
		} else {
			newUser.Wrappings = latestVisits(newUser.Wrappings)
			users = append(users, newUser)
		}
		return users, nil
	})
	if err != nil {
		log.Println("Failed to save new users. Error: " + err.Error())
		return errors.New("Failed to save new users.")
	}
	return nil
}

// latestVisits returns the last maxUserVisits visits. Visits are appended in
// order, so those are the most recent.
func latestVisits(visits []models.WrapperrHistoryEntry) []models.WrapperrHistoryEntry {
	if len(visits) <= maxUserVisits {
		return visits
	}
	return append([]models.WrapperrHistoryEntry(nil), visits[len(visits)-maxUserVisits:]...)
}

// ErrUserNotFound is returned by UsersGetUser when no user has the given ID.
var ErrUserNotFound = errors.New("User not found.")

func UsersGetUser(userID int) (user models.WrapperrUser, err error) {
	users, err := files.GetUsers()
	if err != nil {
		log.Println("Failed to get users. Error: " + err.Error())
		return models.WrapperrUser{}, errors.New("Failed to get users.")
	}

	for _, foundUser := range users {
		if foundUser.UserID == userID {
			return foundUser, nil
		}
	}

	return models.WrapperrUser{}, ErrUserNotFound
}

// UsersSetIgnore sets whether a user's plays are left out of the statistics.
func UsersSetIgnore(userID int, ignore bool) error {
	return files.UpdateUsers(func(users []models.WrapperrUser) ([]models.WrapperrUser, error) {
		for index := range users {
			if users[index].UserID == userID {
				users[index].Ignore = ignore
				return users, nil
			}
		}
		return nil, ErrUserNotFound
	})
}

func UsersGetIgnoredUserIDs() (users []int, err error) {
	users = []int{}

	foundUsers, err := files.GetUsers()
	if err != nil {
		log.Println("Failed to get users. Error: " + err.Error())
		return users, errors.New("Failed to get users.")
	}

	for _, foundUser := range foundUsers {
		if foundUser.Ignore {
			users = append(users, foundUser.UserID)
		}
	}

	return users, nil
}

// mergeTautulliUsers updates the stored users with the users Tautulli reports
// (one entry per user and server). Name, e-mail, active state and servers come
// from Tautulli. Wrapperr's own data, the ignore flag and the visit history,
// is kept from the stored user, so a sync never undoes an admin's change.
// Users Tautulli no longer reports are left as they are.
//
// An entry with an is_active other than 0 or 1 is skipped and logged. The
// sync runs on every statistics request, so failing it over one odd entry
// would break the statistics for everyone.
func mergeTautulliUsers(stored []models.WrapperrUser, tautulliUsers []models.TautulliUserGroup) []models.WrapperrUser {
	// Collapse the per-server entries into one user each.
	reported := []models.WrapperrUser{}
	reportedIndex := map[int]int{}
	for _, group := range tautulliUsers {
		var active bool
		switch group.TautulliUser.IsActive {
		case 1:
			active = true
		case 0:
			active = false
		default:
			log.Println("Skipping user ID " + strconv.Itoa(group.TautulliUser.UserID) + " from Tautulli server '" + utilities.SanitizeLogValue(group.TautulliServer) + "' in the user sync: is_active is " + strconv.Itoa(group.TautulliUser.IsActive) + ", expected 0 or 1.")
			continue
		}

		if index, found := reportedIndex[group.TautulliUser.UserID]; found {
			// Active on any server means active.
			reported[index].Active = reported[index].Active || active
			reported[index].TautulliServers = append(reported[index].TautulliServers, group.TautulliServer)
			continue
		}

		reportedIndex[group.TautulliUser.UserID] = len(reported)
		reported = append(reported, models.WrapperrUser{
			FriendlyName:    group.TautulliUser.FriendlyName,
			User:            group.TautulliUser.Username,
			UserID:          group.TautulliUser.UserID,
			Email:           group.TautulliUser.Email,
			TautulliServers: []string{group.TautulliServer},
			Active:          active,
			Wrappings:       []models.WrapperrHistoryEntry{},
		})
	}

	storedIndex := map[int]int{}
	for index, user := range stored {
		storedIndex[user.UserID] = index
	}

	for _, user := range reported {
		index, found := storedIndex[user.UserID]
		if !found {
			stored = append(stored, user)
			continue
		}
		stored[index].FriendlyName = user.FriendlyName
		stored[index].User = user.User
		stored[index].Email = user.Email
		stored[index].Active = user.Active
		stored[index].TautulliServers = user.TautulliServers
	}

	return stored
}
