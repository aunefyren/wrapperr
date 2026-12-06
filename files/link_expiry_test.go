package files

import (
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/models"
)

func TestShareLinkExpired(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.Local)
	for date, want := range map[string]bool{
		"2026-12-10": false,
		"2026-12-04": false,
		"2026-12-02": true,
		"2025-01-01": true,
	} {
		got, err := ShareLinkExpired(date, now)
		if err != nil || got != want {
			t.Errorf("ShareLinkExpired(%s) = %v, %v; want %v", date, got, err, want)
		}
	}
	if _, err := ShareLinkExpired("not-a-date", now); err == nil {
		t.Error("an invalid date is not an error")
	}
}

// Housekeeping decides and deletes under one lock, so a link saved again in
// between (fresh date) is kept.
func TestDeleteLinkIfExpiredKeepsFreshLink(t *testing.T) {
	if err := SetConfigDir(t.TempDir()); err != nil {
		t.Fatalf("SetConfigDir: %v", err)
	}
	t.Cleanup(func() { SetConfigDir("./config") })

	now := time.Now()
	old := models.WrapperrShareLink{UserID: 7, Hash: "h", Date: now.AddDate(0, 0, -30).Format("2006-01-02")}
	if err := SaveLink(&old, true); err != nil {
		t.Fatalf("SaveLink: %v", err)
	}
	fresh := models.WrapperrShareLink{UserID: 7, Hash: "h2", Date: now.Format("2006-01-02")}
	if err := SaveLink(&fresh, true); err != nil {
		t.Fatalf("SaveLink: %v", err)
	}
	if deleted, err := deleteLinkIfExpired("7", now); err != nil || deleted {
		t.Fatalf("fresh link: deleted=%v err=%v", deleted, err)
	}

	if err := SaveLink(&old, true); err != nil {
		t.Fatalf("SaveLink: %v", err)
	}
	if deleted, err := deleteLinkIfExpired("7", now); err != nil || !deleted {
		t.Fatalf("expired link: deleted=%v err=%v", deleted, err)
	}
	if _, err := GetLink("7"); err == nil {
		t.Fatal("expired link still on disk")
	}
}
