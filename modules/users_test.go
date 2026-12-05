package modules

import (
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/models"
)

func tautulliUser(id int, name string, active int, server string) models.TautulliUserGroup {
	return models.TautulliUserGroup{
		TautulliUser: models.TautulliUser{
			UserID:       id,
			Username:     name,
			FriendlyName: name + " friendly",
			Email:        name + "@example.invalid",
			IsActive:     active,
		},
		TautulliServer: server,
	}
}

// The sync must keep what only Wrapperr knows: the ignore flag an admin set
// and the visit history. It used to write back a stale ignore flag.
func TestMergeTautulliUsersKeepsWrapperrData(t *testing.T) {
	visit := models.WrapperrHistoryEntry{Date: time.Unix(1700000000, 0).UTC(), IP: "192.0.2.1"}
	stored := []models.WrapperrUser{
		{UserID: 1, User: "old-name", Ignore: true, Wrappings: []models.WrapperrHistoryEntry{visit}, TautulliServers: []string{"gone"}},
		{UserID: 9, User: "only-in-wrapperr", Ignore: true},
	}
	reported := []models.TautulliUserGroup{
		tautulliUser(1, "kari", 0, "server-a"),
		tautulliUser(1, "kari", 1, "server-b"),
		tautulliUser(2, "ola", 1, "server-a"),
	}

	merged, err := mergeTautulliUsers(stored, reported)
	if err != nil {
		t.Fatalf("mergeTautulliUsers: %v", err)
	}
	if len(merged) != 3 {
		t.Fatalf("got %d users, want 3: %+v", len(merged), merged)
	}

	kari := merged[0]
	if kari.User != "kari" || kari.Email != "kari@example.invalid" || kari.FriendlyName != "kari friendly" {
		t.Errorf("Tautulli details not applied: %+v", kari)
	}
	if !kari.Active {
		t.Error("a user active on one server should be active")
	}
	if len(kari.TautulliServers) != 2 || kari.TautulliServers[0] != "server-a" || kari.TautulliServers[1] != "server-b" {
		t.Errorf("servers = %v, want [server-a server-b]", kari.TautulliServers)
	}
	if !kari.Ignore {
		t.Error("the ignore flag was reset by the sync")
	}
	if len(kari.Wrappings) != 1 || !kari.Wrappings[0].Date.Equal(visit.Date) {
		t.Errorf("visit history lost: %+v", kari.Wrappings)
	}

	if merged[1].UserID != 9 || !merged[1].Ignore {
		t.Errorf("a user Tautulli no longer reports should be left as is: %+v", merged[1])
	}

	ola := merged[2]
	if ola.UserID != 2 || ola.Ignore || ola.Wrappings == nil {
		t.Errorf("new user not added correctly: %+v", ola)
	}
}

// An is_active other than 0 or 1 used to dereference a nil error and panic.
func TestMergeTautulliUsersRejectsUnknownActiveValue(t *testing.T) {
	_, err := mergeTautulliUsers(nil, []models.TautulliUserGroup{tautulliUser(1, "kari", 2, "server-a")})
	if err == nil {
		t.Fatal("expected an error for is_active 2")
	}
}
