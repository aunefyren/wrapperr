package main

import "strings"

// Scenarios are chosen by the Tautulli API key, so they can be switched from
// the Wrapperr admin UI (Tautulli settings) without restarting anything.
type Scenario struct {
	Key         string
	Description string
}

var scenarios = []Scenario{
	{"demo", "Normal seeded data."},
	{"empty", "Users exist but there is no watch history."},
	{"xss", "HTML/JS payloads in friendly names and every title field."},
	{"xss-error", "Every command fails with an HTML/JS payload in the Tautulli error message."},
	{"traversal", "Path traversal / odd values in thumb paths and rating keys (poster handling)."},
	{"malformed", "status returns non-JSON 200, other commands return an HTML 500 that echoes the API key."},
	{"redirect", "Every request gets a 302 to /__mock/canary/redirect on this mock (redirect-following checks)."},
	{"slow", "Responses are delayed past Wrapperr's 30s client timeout (MOCK_SLOW_SECONDS)."},
	{"huge", "get_history returns a very large page for every day."},
}

func scenarioFor(apiKey string) (Scenario, bool) {
	for _, s := range scenarios {
		if s.Key == apiKey {
			return s, true
		}
	}
	return Scenario{}, false
}

const (
	xssFriendly = `<img src=x onerror=alert('xss-friendly-name')>`
	xssTitle    = `"><svg onload=alert('xss-title')>`
	xssMessage  = `<img src=x onerror=alert('xss-tautulli-message')>`
)

func xssify(s string) string {
	if s == "" {
		return xssTitle
	}
	return s + " " + xssTitle
}

func applyXSSHistory(items []HistoryItem) []HistoryItem {
	out := make([]HistoryItem, len(items))
	for i, it := range items {
		it.FriendlyName = xssFriendly
		it.Title = xssify(it.Title)
		it.FullTitle = xssify(it.FullTitle)
		it.GrandparentTitle = xssify(it.GrandparentTitle)
		it.ParentTitle = xssify(it.ParentTitle)
		it.OriginalTitle = xssify(it.OriginalTitle)
		out[i] = it
	}
	return out
}

func applyTraversalHistory(items []HistoryItem) []HistoryItem {
	thumbs := []string{
		"/library/metadata/1/thumb/../../../../etc/passwd",
		"http://169.254.169.254/latest/meta-data/",
		"//evil.example/poster.jpg",
		"/library/metadata/1/thumb/%2e%2e%2f%2e%2e%2fsecret",
	}
	keys := []any{"../../config/config", "1;id", -1, 1.5e20}
	out := make([]HistoryItem, len(items))
	for i, it := range items {
		it.Thumb = thumbs[i%len(thumbs)]
		it.RatingKey = keys[i%len(keys)]
		out[i] = it
	}
	return out
}

func xssUser(name string) string {
	return strings.TrimSpace(name + " " + xssFriendly)
}
