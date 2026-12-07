package files

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/aunefyren/wrapperr/models"
)

// readAdminFile returns admin.json as stored on disk, bypassing GetAdminConfig.
func readAdminFile(t *testing.T) models.AdminConfig {
	t.Helper()
	file, err := os.ReadFile(admin_config_path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	stored := models.AdminConfig{}
	if err := json.Unmarshal(file, &stored); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	return stored
}

// admin.json from before v3.4.0 has no session epoch. Reading it starts the
// epoch at 1, once, which ends the admin sessions issued by the old version.
func TestAdminEpochStartsAtOneOnUpgrade(t *testing.T) {
	useTempConfigDir(t)

	if err := os.WriteFile(admin_config_path, []byte(`{"admin_username":"admin","admin_password":"hash","admin_mfa_secret":""}`), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	for i := 0; i < 2; i++ {
		adminConfig, err := GetAdminConfig()
		if err != nil {
			t.Fatalf("GetAdminConfig: %v", err)
		}
		if adminConfig.SessionEpoch != 1 {
			t.Fatalf("read %d: epoch %d, want 1", i, adminConfig.SessionEpoch)
		}
		if stored := readAdminFile(t); stored.SessionEpoch != 1 {
			t.Fatalf("read %d: stored epoch %d, want 1", i, stored.SessionEpoch)
		}
	}
}

// A raised epoch is never lowered or bumped again by a read.
func TestAdminEpochReadKeepsHigherEpoch(t *testing.T) {
	useTempConfigDir(t)

	if err := SaveAdminConfig(models.AdminConfig{AdminUsername: "admin", AdminPassword: "hash", SessionEpoch: 5}); err != nil {
		t.Fatalf("SaveAdminConfig: %v", err)
	}
	adminConfig, err := GetAdminConfig()
	if err != nil {
		t.Fatalf("GetAdminConfig: %v", err)
	}
	if adminConfig.SessionEpoch != 5 {
		t.Fatalf("epoch %d, want 5", adminConfig.SessionEpoch)
	}
}

// Before the server is claimed there is no admin, so nothing is bumped.
func TestAdminEpochUnclaimedStaysZero(t *testing.T) {
	useTempConfigDir(t)

	adminConfig, err := GetAdminConfig()
	if err != nil {
		t.Fatalf("GetAdminConfig: %v", err)
	}
	if adminConfig.SessionEpoch != 0 {
		t.Fatalf("epoch %d before claim, want 0", adminConfig.SessionEpoch)
	}
}

// The first admin starts at epoch 1, so no admin token without an epoch is
// ever issued.
func TestClaimAdminStartsEpochAtOne(t *testing.T) {
	useTempConfigDir(t)

	if err := ClaimAdmin(models.AdminConfig{AdminUsername: "admin", AdminPassword: "hash"}); err != nil {
		t.Fatalf("ClaimAdmin: %v", err)
	}
	if stored := readAdminFile(t); stored.SessionEpoch != 1 {
		t.Fatalf("stored epoch %d after claim, want 1", stored.SessionEpoch)
	}
}
