package modules

import (
	"testing"
	"time"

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

// The year top lists are shown to every user: whatever obfuscate_other_users
// says, they must not tell who played a title, when, or which episode or track.
func TestYearListsCarryNoViewerData(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	playAt := int(start.AddDate(0, 2, 0).Unix())
	victim := func(e models.TautulliEntry) models.TautulliEntry {
		e.User, e.FriendlyName, e.UserID = "victim_plex_name", "Victim Friendly", 222
		e.RowID, e.Date, e.PercentComplete = 99, playAt, 87
		e.Duration, e.PausedCounter = 3600, 2
		return e
	}
	requester := func(e models.TautulliEntry) models.TautulliEntry {
		e.User, e.FriendlyName, e.UserID = "me", "Me", 111
		e.RowID, e.Date = 100, playAt+60
		e.Duration, e.PausedCounter = 1800, 1
		return e
	}
	movie := models.TautulliEntry{MediaType: "movie", Title: "Shared Movie", FullTitle: "Shared Movie", Year: 2001, RatingKey: 10, Thumb: "/library/metadata/10/thumb/1"}
	episode := models.TautulliEntry{MediaType: "episode", Title: "Secret Episode", FullTitle: "Shared Show - Secret Episode", ParentTitle: "Season 1",
		GrandparentTitle: "Shared Show", RatingKey: 21, ParentRatingKey: 20, GrandparentRatingKey: 19, Year: 2020, Thumb: "/library/metadata/21/thumb/1"}
	track := models.TautulliEntry{MediaType: "track", Title: "Secret Track", ParentTitle: "Secret Album", GrandparentTitle: "Shared Artist",
		RatingKey: 31, ParentRatingKey: 30, GrandparentRatingKey: 29, Thumb: "/library/metadata/30/thumb/1"}
	days := []models.WrapperrDay{{Date: "2026-03-01", DataComplete: true, Data: []models.TautulliEntry{
		victim(movie), victim(episode), victim(track), requester(movie), requester(episode), requester(track),
	}}}

	for _, mode := range []string{"obfuscate", "plex_username", "friendly_name"} {
		t.Run(mode, func(t *testing.T) {
			var config models.WrapperrConfig
			config.WrappedStart = int(start.Unix())
			config.WrappedEnd = int(start.AddDate(1, 0, -1).Unix())
			config.WrapperrCustomize.ObfuscateOtherUsers = mode
			config.WrapperrCustomize.GetYearStatsMovies = true
			config.WrapperrCustomize.GetYearStatsShows = true
			config.WrapperrCustomize.GetYearStatsMusic = true
			config.WrapperrCustomize.GetYearStatsLeaderboard = true

			reply, err := WrapperrLoopData(111, config, days, models.WrapperrStatisticsReply{}, time.UTC)
			if err != nil {
				t.Fatalf("WrapperrLoopData: %v", err)
			}
			year := reply.YearStats
			lists := map[string][]models.TautulliEntry{
				"movies_duration": year.YearMovies.Data.MoviesDuration, "movies_plays": year.YearMovies.Data.MoviesPlays,
				"shows_duration": year.YearShows.Data.ShowsDuration, "shows_plays": year.YearShows.Data.ShowsPlays,
				"artists_duration": year.YearMusic.Data.ArtistsDuration, "artists_plays": year.YearMusic.Data.ArtistsPlays,
			}
			for name, list := range lists {
				if len(list) != 1 {
					t.Fatalf("%s = %+v, want one entry", name, list)
				}
				entry := list[0]
				if entry.User != "" || entry.FriendlyName != "" || entry.UserID != 0 || entry.RowID != 0 || entry.Date != 0 || entry.PercentComplete != 0 {
					t.Errorf("%s carries viewer data: %+v", name, entry)
				}
				if entry.FullTitle != "" || entry.ParentTitle != "" || entry.ParentRatingKey != 0 {
					t.Errorf("%s carries the played item: %+v", name, entry)
				}
				// Both users' plays are counted.
				if entry.Plays != 2 || entry.Duration != 5400 || entry.PausedCounter != 3 {
					t.Errorf("%s totals = %d plays, %ds, %d pauses; want 2, 5400, 3", name, entry.Plays, entry.Duration, entry.PausedCounter)
				}
			}

			if m := year.YearMovies.Data.MoviesPlays[0]; m.Title != "Shared Movie" || m.Year != 2001 || m.RatingKey != 10 || m.Thumb != movie.Thumb {
				t.Errorf("movie entry = %+v", m)
			}
			if s := year.YearShows.Data.ShowsPlays[0]; s.Title != "" || s.GrandparentTitle != "Shared Show" || s.RatingKey != 19 || s.Thumb != "/library/metadata/19/thumb" {
				t.Errorf("show entry = %+v", s)
			}
			if a := year.YearMusic.Data.ArtistsPlays[0]; a.Title != "" || a.GrandparentTitle != "Shared Artist" || a.RatingKey != 29 || a.Thumb != "/library/metadata/29/thumb" {
				t.Errorf("artist entry = %+v", a)
			}
		})
	}
}

func TestScrubYearListsKeepsTotals(t *testing.T) {
	var reply models.WrapperrStatisticsReply
	reply.YearStats.YearShows.Data.ShowsDuration = []models.TautulliEntry{{MediaType: "episode", GrandparentTitle: "Show", GrandparentRatingKey: 5,
		RatingKey: 5, Thumb: "/library/metadata/5/thumb", Title: "Episode", User: "victim", FriendlyName: "Victim", UserID: 222, RowID: 9, Date: 1, Plays: 4, Duration: 7200, PausedCounter: 3}}

	ScrubYearLists(&reply)

	got := reply.YearStats.YearShows.Data.ShowsDuration[0]
	want := models.TautulliEntry{MediaType: "episode", GrandparentTitle: "Show", GrandparentRatingKey: 5, RatingKey: 5, Thumb: "/library/metadata/5/thumb", Plays: 4, Duration: 7200, PausedCounter: 3}
	if got != want {
		t.Errorf("scrubbed entry = %+v, want %+v", got, want)
	}
	if reply.YearStats.YearMovies.Data.MoviesPlays != nil {
		t.Error("an absent list became non-nil")
	}
}
