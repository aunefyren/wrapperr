package main

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Introspection endpoints under /__mock/ (both modes):
//
//	GET  /__mock/health             liveness
//	GET  /__mock/info               mode, users, scenarios
//	GET  /__mock/requests[?path=x]  recorded requests, newest last (secrets NOT redacted)
//	POST /__mock/reset              clear recorded requests and canary hits
//	ANY  /__mock/canary/<anything>  records a hit; use as an SSRF/redirect target
//	GET  /__mock/canary-hits        canary hits only

type recordedRequest struct {
	Time       time.Time           `json:"time"`
	Method     string              `json:"method"`
	Path       string              `json:"path"`
	RawQuery   string              `json:"raw_query"`
	Headers    map[string][]string `json:"headers"`
	Body       string              `json:"body,omitempty"`
	RemoteAddr string              `json:"remote_addr"`
}

type recorder struct {
	mu       sync.Mutex
	requests []recordedRequest
	canary   []recordedRequest
	limit    int
}

func (rec *recorder) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/__mock/") && !strings.HasPrefix(r.URL.Path, "/__mock/canary/") && !strings.HasPrefix(r.URL.Path, "/__mock/plex/") {
			next.ServeHTTP(w, r)
			return
		}
		var body []byte
		if r.Body != nil {
			body, _ = io.ReadAll(io.LimitReader(r.Body, 1<<16))
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		entry := recordedRequest{
			Time: time.Now(), Method: r.Method, Path: r.URL.Path, RawQuery: r.URL.RawQuery,
			Headers: r.Header.Clone(), Body: string(body), RemoteAddr: r.RemoteAddr,
		}
		rec.mu.Lock()
		rec.requests = append(rec.requests, entry)
		if len(rec.requests) > rec.limit {
			rec.requests = rec.requests[len(rec.requests)-rec.limit:]
		}
		if strings.HasPrefix(r.URL.Path, "/__mock/canary/") {
			rec.canary = append(rec.canary, entry)
		}
		rec.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

func (rec *recorder) routes(mux *http.ServeMux, mode string) {
	mux.HandleFunc("/__mock/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "mode": mode})
	})
	mux.HandleFunc("/__mock/info", func(w http.ResponseWriter, r *http.Request) {
		type userInfo struct {
			ID           int    `json:"id"`
			Username     string `json:"username"`
			FriendlyName string `json:"friendly_name"`
			Email        string `json:"email"`
			Active       bool   `json:"active"`
			InTautulli   bool   `json:"in_tautulli"`
			PlexToken    string `json:"plex_token"`
		}
		var list []userInfo
		for _, u := range allPlexUsers() {
			list = append(list, userInfo{u.ID, u.Username, u.FriendlyName, u.Email, u.Active, u.ID != 1999, tokenFor(u)})
		}
		writeJSON(w, http.StatusOK, map[string]any{"mode": mode, "users": list, "scenarios": scenarios})
	})
	mux.HandleFunc("/__mock/requests", func(w http.ResponseWriter, r *http.Request) {
		filter := r.URL.Query().Get("path")
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		rec.mu.Lock()
		out := make([]recordedRequest, 0, len(rec.requests))
		for _, e := range rec.requests {
			if filter == "" || strings.Contains(e.Path+"?"+e.RawQuery, filter) {
				out = append(out, e)
			}
		}
		rec.mu.Unlock()
		if limit > 0 && len(out) > limit {
			out = out[len(out)-limit:]
		}
		writeJSON(w, http.StatusOK, out)
	})
	mux.HandleFunc("/__mock/canary-hits", func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		out := append([]recordedRequest{}, rec.canary...)
		rec.mu.Unlock()
		writeJSON(w, http.StatusOK, out)
	})
	mux.HandleFunc("/__mock/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		rec.mu.Lock()
		rec.requests, rec.canary = nil, nil
		rec.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"reset": true})
	})
	mux.HandleFunc("/__mock/canary/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "canary hit recorded\n")
	})
}
