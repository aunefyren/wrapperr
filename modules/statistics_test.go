package modules

import (
	"testing"

	"github.com/aunefyren/wrapperr/models"
)

func TestWithoutIgnoredUsers(t *testing.T) {
	days := []models.WrapperrDay{
		{Date: "2026-01-01", DataComplete: true, Data: []models.TautulliEntry{{UserID: 1}, {UserID: 2}, {UserID: 3}}},
		{Date: "2026-01-02", Data: []models.TautulliEntry{{UserID: 2}}},
	}

	filtered := withoutIgnoredUsers(days, []int{2})

	if len(filtered) != 2 || filtered[0].Date != "2026-01-01" || !filtered[0].DataComplete {
		t.Fatalf("days changed: %+v", filtered)
	}
	if len(filtered[0].Data) != 2 || filtered[0].Data[0].UserID != 1 || filtered[0].Data[1].UserID != 3 {
		t.Errorf("day 1 = %+v, want users 1 and 3", filtered[0].Data)
	}
	if len(filtered[1].Data) != 0 {
		t.Errorf("day 2 = %+v, want no plays", filtered[1].Data)
	}
	// The input may be the cache that was just saved: it must not change.
	if len(days[0].Data) != 3 || len(days[1].Data) != 1 {
		t.Errorf("input was modified: %+v", days)
	}

	if got := withoutIgnoredUsers(days, nil); len(got[0].Data) != 3 {
		t.Errorf("no ignored users should keep every play")
	}
}
