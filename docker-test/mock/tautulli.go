package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type tautulliServer struct {
	history     *historyStore
	slowSeconds int
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func tautulliOK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, map[string]any{
		"response": map[string]any{"result": "success", "message": nil, "data": data},
	})
}

func tautulliErr(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"response": map[string]any{"result": "error", "message": message, "data": map[string]any{}},
	})
}

// ServeHTTP handles /api/v2 and any prefixed variant (/tautulli/api/v2) so the
// tautulli_root setting can be exercised.
func (t *tautulliServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(strings.TrimRight(r.URL.Path, "/"), "/api/v2") {
		http.NotFound(w, r)
		return
	}

	q := r.URL.Query()
	apiKey := q.Get("apikey")
	cmd := q.Get("cmd")

	scenario, ok := scenarioFor(apiKey)
	if !ok {
		tautulliErr(w, http.StatusUnauthorized, "Invalid apikey")
		return
	}

	switch scenario.Key {
	case "redirect":
		http.Redirect(w, r, "http://"+r.Host+"/__mock/canary/redirect?from="+cmd, http.StatusFound)
		return
	case "slow":
		time.Sleep(time.Duration(t.slowSeconds) * time.Second)
	case "xss-error":
		tautulliErr(w, http.StatusOK, xssMessage)
		return
	case "malformed":
		if cmd == "status" {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<html><body>Definitely not JSON</body></html>")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "<html><body><h1>500 Internal Server Error</h1><p>Traceback: request with apikey=%s failed</p></body></html>", apiKey)
		return
	}

	switch cmd {
	case "status":
		tautulliOK(w, map[string]any{})
	case "get_users":
		t.getUsers(w, scenario)
	case "get_history":
		t.getHistory(w, r, scenario)
	case "pms_image_proxy":
		servePoster(w, q.Get("img")+"|"+q.Get("rating_key"))
	default:
		tautulliErr(w, http.StatusBadRequest, "Unknown command: "+cmd)
	}
}

func (t *tautulliServer) getUsers(w http.ResponseWriter, scenario Scenario) {
	list := []map[string]any{{
		// Tautulli always reports a "Local" pseudo-user with ID 0.
		"row_id": 1, "user_id": 0, "username": "Local", "friendly_name": "Local", "thumb": "",
		"email": "", "is_active": 1, "is_admin": 0, "is_home_user": 0, "is_allow_sync": 0,
		"is_restricted": 0, "do_notify": 1, "keep_history": 1, "allow_guest": 0,
		"server_token": "", "shared_libraries": "", "filter_all": "", "filter_movies": "",
		"filter_tv": "", "filter_music": "", "filter_photos": "",
	}}
	for i, u := range users {
		friendly := u.FriendlyName
		if scenario.Key == "xss" {
			friendly = xssUser(friendly)
		}
		list = append(list, map[string]any{
			"row_id": i + 2, "user_id": u.ID, "username": u.Username, "friendly_name": friendly,
			"thumb": fmt.Sprintf("https://plex.tv/users/mock%d/avatar", u.ID), "email": u.Email,
			"is_active": boolInt(u.Active), "is_admin": boolInt(u.Admin), "is_home_user": 0,
			"is_allow_sync": 1, "is_restricted": 0, "do_notify": 1, "keep_history": 1, "allow_guest": 0,
			"server_token": "", "shared_libraries": "1;2;3", "filter_all": "", "filter_movies": "",
			"filter_tv": "", "filter_music": "", "filter_photos": "",
		})
	}
	tautulliOK(w, list)
}

func (t *tautulliServer) getHistory(w http.ResponseWriter, r *http.Request, scenario Scenario) {
	q := r.URL.Query()

	var items []HistoryItem
	if scenario.Key != "empty" {
		date := q.Get("start_date")
		if date == "" {
			// Without a date, return the last few days (enough for manual poking).
			now := time.Now().In(t.history.loc)
			for d := 0; d < 7; d++ {
				items = append(items, t.history.Day(now.AddDate(0, 0, -d).Format("2006-01-02"))...)
			}
		} else {
			items = t.history.Day(date)
		}
	}

	filtered := make([]HistoryItem, 0, len(items))
	sections := splitInts(q.Get("section_id"))
	userID, _ := strconv.Atoi(q.Get("user_id"))
	mediaType := q.Get("media_type")
	for _, it := range items {
		if len(sections) > 0 && !containsInt(sections, it.SectionID) {
			continue
		}
		if userID != 0 && it.UserID != userID {
			continue
		}
		if mediaType != "" && it.MediaType != mediaType {
			continue
		}
		filtered = append(filtered, it)
	}

	if q.Get("order_dir") == "asc" {
		for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
			filtered[i], filtered[j] = filtered[j], filtered[i]
		}
	}

	switch scenario.Key {
	case "xss":
		filtered = applyXSSHistory(filtered)
	case "traversal":
		filtered = applyTraversalHistory(filtered)
	case "huge":
		if len(filtered) > 0 {
			big := make([]HistoryItem, 0, 20000)
			for len(big) < 20000 {
				big = append(big, filtered...)
			}
			filtered = big
		}
	}

	total := len(filtered)
	start, _ := strconv.Atoi(q.Get("start"))
	length, err := strconv.Atoi(q.Get("length"))
	if err != nil || length <= 0 {
		length = 25
	}
	if scenario.Key == "huge" {
		length = total
	}
	if start > total {
		start = total
	}
	end := start + length
	if end > total {
		end = total
	}

	tautulliOK(w, map[string]any{
		"recordsFiltered": total,
		"recordsTotal":    total,
		"data":            filtered[start:end],
		"draw":            1,
		"filter_duration": "0 mins",
		"total_duration":  "0 mins",
	})
}

func splitInts(s string) []int {
	var out []int
	for _, p := range strings.Split(s, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func containsInt(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// servePoster renders a deterministic 2:3 "poster" (gradient + stripes) whose
// colours are derived from the requested image path, so every title looks
// different but needs no binary assets.
func servePoster(w http.ResponseWriter, seed string) {
	h := fnv.New32a()
	h.Write([]byte(seed))
	v := h.Sum32()
	c1 := color.RGBA{uint8(v), uint8(v >> 8), uint8(v >> 16), 255}
	c2 := color.RGBA{255 - c1.R/2, 255 - c1.G/2, 255 - c1.B/2, 255}

	const width, height = 200, 300
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			t := float64(y) / height
			c := color.RGBA{
				uint8(float64(c1.R)*(1-t) + float64(c2.R)*t),
				uint8(float64(c1.G)*(1-t) + float64(c2.G)*t),
				uint8(float64(c1.B)*(1-t) + float64(c2.B)*t),
				255,
			}
			if (x+y+int(v%40))%40 < 4 {
				c = color.RGBA{255, 255, 255, 90}
			}
			img.Set(x, y, c)
		}
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_ = png.Encode(w, img)
}
