package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"sync"
	"time"
)

// HistoryItem mirrors one row of Tautulli's get_history "data" array.
// Field names/types follow models.TautulliHistoryItem in the Wrapperr repo.
type HistoryItem struct {
	ReferenceID           int    `json:"reference_id"`
	RowID                 int    `json:"row_id"`
	ID                    int    `json:"id"`
	Date                  int64  `json:"date"`
	Started               int64  `json:"started"`
	Stopped               int64  `json:"stopped"`
	Duration              int    `json:"duration"`
	PausedCounter         int    `json:"paused_counter"`
	UserID                int    `json:"user_id"`
	User                  string `json:"user"`
	FriendlyName          string `json:"friendly_name"`
	Platform              string `json:"platform"`
	Product               string `json:"product"`
	Player                string `json:"player"`
	IPAddress             string `json:"ip_address"`
	Live                  int    `json:"live"`
	MachineID             string `json:"machine_id"`
	Location              string `json:"location"`
	Secure                int    `json:"secure"`
	Relayed               int    `json:"relayed"`
	MediaType             string `json:"media_type"`
	RatingKey             any    `json:"rating_key"`
	ParentRatingKey       any    `json:"parent_rating_key"`
	GrandparentRatingKey  any    `json:"grandparent_rating_key"`
	FullTitle             string `json:"full_title"`
	Title                 string `json:"title"`
	ParentTitle           string `json:"parent_title"`
	GrandparentTitle      string `json:"grandparent_title"`
	OriginalTitle         string `json:"original_title"`
	Year                  any    `json:"year"`
	MediaIndex            any    `json:"media_index"`
	ParentMediaIndex      any    `json:"parent_media_index"`
	Thumb                 string `json:"thumb"`
	OriginallyAvailableAt string `json:"originally_available_at"`
	GUID                  string `json:"guid"`
	TranscodeDecision     string `json:"transcode_decision"`
	PercentComplete       int    `json:"percent_complete"`
	WatchedStatus         any    `json:"watched_status"`
	GroupCount            int    `json:"group_count"`
	GroupIDs              string `json:"group_ids"`
	State                 any    `json:"state"`
	SessionKey            any    `json:"session_key"`
	SectionID             int    `json:"section_id"`
}

// History is generated per calendar day, seeded by the date and user ID, so a
// given date always yields the same plays no matter when the mock started.
// This keeps Wrapperr's on-disk cache consistent across mock restarts.
type historyStore struct {
	loc  *time.Location
	mu   sync.Mutex
	days map[string][]HistoryItem
}

func newHistoryStore(loc *time.Location) *historyStore {
	return &historyStore{loc: loc, days: map[string][]HistoryItem{}}
}

// maxHistoryDays limits how far back plays exist.
const maxHistoryDays = 800

// Day returns all plays that started on the given local date (YYYY-MM-DD),
// newest first, hiding plays that have not "happened" yet today.
func (h *historyStore) Day(date string) []HistoryItem {
	day, err := time.ParseInLocation("2006-01-02", date, h.loc)
	if err != nil {
		return nil
	}
	now := time.Now().In(h.loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, h.loc)
	if day.After(today) || today.Sub(day) > maxHistoryDays*24*time.Hour {
		return nil
	}

	h.mu.Lock()
	items, ok := h.days[date]
	if !ok {
		items = generateDay(day)
		h.days[date] = items
	}
	h.mu.Unlock()

	if day.Equal(today) {
		visible := make([]HistoryItem, 0, len(items))
		for _, it := range items {
			if it.Stopped <= now.Unix() {
				visible = append(visible, it)
			}
		}
		return visible
	}
	return items
}

func weightedPick(rng *rand.Rand, n int, favourites []int) int {
	weights := make([]int, n)
	total := 0
	for i := range weights {
		weights[i] = 1
		for _, f := range favourites {
			if f == i {
				weights[i] = 8
			}
		}
		total += weights[i]
	}
	r := rng.Intn(total)
	for i, w := range weights {
		if r < w {
			return i
		}
		r -= w
	}
	return n - 1
}

func generateDay(day time.Time) []HistoryItem {
	dateKey, _ := strconv.Atoi(day.Format("20060102"))
	var items []HistoryItem

	for _, u := range users {
		if u.DailyChance == 0 {
			continue
		}
		rng := rand.New(rand.NewSource(int64(dateKey)*7919 + int64(u.ID)))

		// More activity on weekends.
		chance := u.DailyChance
		if wd := day.Weekday(); wd == time.Saturday || wd == time.Sunday {
			chance += 15
		}
		if rng.Intn(100) >= chance {
			continue
		}

		// Sessions start in the evening and run back to back.
		cursor := day.Add(time.Duration(16*60+rng.Intn(300)) * time.Minute)
		sessions := 1 + rng.Intn(3)
		for s := 0; s < sessions; s++ {
			kind := pickKind(rng, u)
			switch kind {
			case "movie":
				it := moviePlay(rng, u, cursor)
				items = append(items, it)
				cursor = time.Unix(it.Stopped, 0).Add(time.Duration(5+rng.Intn(30)) * time.Minute)
			case "episode":
				// Binge one to three episodes of the same show.
				showIdx := weightedPick(rng, len(shows), u.FavShows)
				for e := 0; e < 1+rng.Intn(3); e++ {
					it := episodePlay(rng, u, showIdx, cursor)
					items = append(items, it)
					cursor = time.Unix(it.Stopped, 0).Add(time.Duration(1+rng.Intn(10)) * time.Minute)
				}
			case "track":
				artistIdx := weightedPick(rng, len(artists), u.FavArtists)
				for t := 0; t < 3+rng.Intn(8); t++ {
					it := trackPlay(rng, u, artistIdx, cursor)
					items = append(items, it)
					cursor = time.Unix(it.Stopped, 0)
				}
			}
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Started > items[j].Started })
	for i := range items {
		id := dateKey*1000 + i
		items[i].ID, items[i].RowID, items[i].ReferenceID = id, id, id
		items[i].GroupIDs = strconv.Itoa(id)
	}
	return items
}

func pickKind(rng *rand.Rand, u User) string {
	total := u.MovieW + u.ShowW + u.MusicW
	r := rng.Intn(total)
	switch {
	case r < u.MovieW:
		return "movie"
	case r < u.MovieW+u.ShowW:
		return "episode"
	default:
		return "track"
	}
}

func basePlay(rng *rand.Rand, u User, start time.Time, runtimeSec int, percent int) HistoryItem {
	watched := runtimeSec * percent / 100
	paused := 0
	if rng.Intn(4) == 0 {
		paused = 30 + rng.Intn(900)
	}
	if rng.Intn(60) == 0 {
		paused = 3600 + rng.Intn(7200) // the occasional "fell asleep" pause
	}
	return HistoryItem{
		Date:              start.Unix(),
		Started:           start.Unix(),
		Stopped:           start.Unix() + int64(watched+paused),
		Duration:          watched,
		PausedCounter:     paused,
		UserID:            u.ID,
		User:              u.Username,
		FriendlyName:      u.FriendlyName,
		Platform:          u.Platform,
		Product:           "Plex for " + u.Platform,
		Player:            u.Player,
		IPAddress:         fmt.Sprintf("192.168.1.%d", u.ID%250),
		MachineID:         fmt.Sprintf("mock-device-%d", u.ID),
		Location:          "lan",
		Secure:            1,
		PercentComplete:   percent,
		WatchedStatus:     boolInt(percent >= 90),
		TranscodeDecision: []string{"direct play", "direct play", "copy", "transcode"}[rng.Intn(4)],
		GroupCount:        1,
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func thumbPath(ratingKey int) string {
	return fmt.Sprintf("/library/metadata/%d/thumb/1700000000", ratingKey)
}

func moviePlay(rng *rand.Rand, u User, start time.Time) HistoryItem {
	idx := rng.Intn(len(movies))
	m := movies[idx]
	percent := 100
	if rng.Intn(5) == 0 {
		percent = 40 + rng.Intn(55)
	}
	rk := 10000 + idx
	it := basePlay(rng, u, start, m.Minutes*60, percent)
	it.MediaType = "movie"
	it.SectionID = sectionMovies
	it.RatingKey, it.ParentRatingKey, it.GrandparentRatingKey = rk, "", ""
	it.Title, it.FullTitle = m.Title, m.Title
	it.Year = m.Year
	it.MediaIndex, it.ParentMediaIndex = "", ""
	it.Thumb = thumbPath(rk)
	it.OriginallyAvailableAt = fmt.Sprintf("%d-%02d-%02d", m.Year, 1+idx%12, 1+idx%28)
	it.GUID = fmt.Sprintf("plex://movie/mock%06d", rk)
	return it
}

func episodePlay(rng *rand.Rand, u User, showIdx int, start time.Time) HistoryItem {
	sh := shows[showIdx]
	season := 1 + rng.Intn(sh.Seasons)
	episode := 1 + rng.Intn(sh.Episodes)
	if rng.Intn(6) == 0 { // everyone rewatches the pilot
		season, episode = 1, 1
	}
	grand := 20000 + showIdx*1000
	parent := grand + season*100
	rk := parent + episode
	percent := 100
	if rng.Intn(8) == 0 {
		percent = 50 + rng.Intn(45)
	}
	epTitle := fmt.Sprintf("Chapter %d", (season-1)*sh.Episodes+episode)
	year := sh.Year + season - 1

	it := basePlay(rng, u, start, sh.Minutes*60, percent)
	it.MediaType = "episode"
	it.SectionID = sectionShows
	it.RatingKey, it.ParentRatingKey, it.GrandparentRatingKey = rk, parent, grand
	it.Title = epTitle
	it.ParentTitle = fmt.Sprintf("Season %d", season)
	it.GrandparentTitle = sh.Title
	it.FullTitle = sh.Title + " - " + epTitle
	it.Year = year
	it.MediaIndex, it.ParentMediaIndex = episode, season
	it.Thumb = thumbPath(grand)
	it.OriginallyAvailableAt = fmt.Sprintf("%d-%02d-%02d", year, 1+episode%12, 1+episode%28)
	it.GUID = fmt.Sprintf("plex://episode/mock%06d", rk)
	return it
}

func trackPlay(rng *rand.Rand, u User, artistIdx int, start time.Time) HistoryItem {
	ar := artists[artistIdx]
	albumIdx := rng.Intn(len(ar.Albums))
	al := ar.Albums[albumIdx]
	trackIdx := rng.Intn(len(al.Tracks))
	grand := 50000 + artistIdx*1000
	parent := grand + (albumIdx+1)*100
	rk := parent + trackIdx + 1

	it := basePlay(rng, u, start, 150+rng.Intn(180), 100)
	it.PausedCounter = 0
	it.Stopped = it.Started + int64(it.Duration)
	it.MediaType = "track"
	it.SectionID = sectionMusic
	it.RatingKey, it.ParentRatingKey, it.GrandparentRatingKey = rk, parent, grand
	it.Title = al.Tracks[trackIdx]
	it.ParentTitle = al.Title
	it.GrandparentTitle = ar.Name
	it.OriginalTitle = ""
	it.FullTitle = ar.Name + " - " + al.Tracks[trackIdx]
	it.Year = al.Year
	it.MediaIndex, it.ParentMediaIndex = trackIdx+1, 1
	it.Thumb = thumbPath(parent)
	it.OriginallyAvailableAt = fmt.Sprintf("%d-06-01", al.Year)
	it.GUID = fmt.Sprintf("plex://track/mock%06d", rk)
	return it
}
