// Command mock is a test double for Tautulli and plex.tv, used by Wrapperr's
// docker-test harness. MOCK_MODE selects which one to serve.
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "time/tzdata"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	mode := env("MOCK_MODE", "tautulli")
	port := env("PORT", "8080")

	loc, err := time.LoadLocation(env("MOCK_TIMEZONE", "Europe/Oslo"))
	if err != nil {
		log.Fatalf("invalid MOCK_TIMEZONE: %v", err)
	}
	slow, _ := strconv.Atoi(env("MOCK_SLOW_SECONDS", "35"))

	rec := &recorder{limit: 2000}
	mux := http.NewServeMux()
	rec.routes(mux, mode)

	switch mode {
	case "tautulli":
		mux.Handle("/", &tautulliServer{history: newHistoryStore(loc), slowSeconds: slow})
	case "plex":
		plex := newPlexServer(os.Getenv("MOCK_PLEX_AUTO_APPROVE"))
		mux.Handle("/", plex)
	default:
		log.Fatalf("unknown MOCK_MODE %q (want tautulli or plex)", mode)
	}

	log.Printf("mock %s listening on :%s", mode, port)
	srv := &http.Server{Addr: ":" + port, Handler: rec.wrap(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
