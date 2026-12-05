---
name: docker-test
description: Run Wrapperr locally in Docker against seeded mock Tautulli and plex.tv, then screenshot pages and validate the UI or API. Use when asked to run, start, demo, or screenshot Wrapperr, to check a change in the real app (not just unit tests), to verify UI rendering or escaping, or to reproduce a security advisory (XSS, SSRF, redirects, path traversal, secret leakage).
---

# Wrapperr docker-test harness

Everything lives in `docker-test/` (full docs: `docker-test/README.md`). The host only needs Docker; the scripts run curl/jq/Playwright in containers.

## Start / rebuild

```sh
cd docker-test && ./up.sh            # setup + build from this checkout + start + seed (idempotent)
./up.sh plexauth                     # Plex Auth mode (mock plex.tv sign-in); ./up.sh search to switch back
```

Re-run `./up.sh` after every code change: it rebuilds the Wrapperr image from the working tree. `./clean.sh && ./up.sh` resets all state. The URLs are printed at the end (default Wrapperr http://localhost:18282, admin `admin` / `Password123`). The ports are deliberately not 8282, which a local dev instance may hold.

## Validate

```sh
./smoke.sh                 # API regression checks; exit code = failures
./ui.sh check              # screenshot every page; exit 1 on JS errors, alert() dialogs, failed/5xx requests
./ui.sh wrapped kari       # one user's wrapped page (handles the Plex popup in plexauth mode)
./ui.sh page /admin/settings --admin
./ui.sh page / --mobile --no-full
```

Look at the results with the Read tool:
- `docker-test/data/screenshots/report.json`: per-page console errors, page errors, dialogs, failed requests, URL. Read this first.
- `docker-test/data/screenshots/<name>.png`: a viewport-sized page is fine to read directly.
- `docker-test/data/screenshots/<name>-tiles/NN.png`: tall pages (the wrapped page is 10-20k px) are sliced into viewport-sized tiles. Read the tiles, not the full-page PNG, which is unreadable once scaled down.

Seeded users: `kari` (shows, has a show buddy), `ola` (movies), `astrid` (music), `demo-owner`, `retired-user` (inactive), `quiet` (no plays), `stranger` (Plex-only, not in Tautulli). Emails are `<user>@test.local`.

## Advisory / hostile-data repros

```sh
./scenario.sh              # list: demo empty xss xss-error traversal malformed redirect slow huge
./scenario.sh xss          # switch (clears Wrapperr cache + mock request log)
./ui.sh check              # a firing payload appears under "dialogs" in report.json
./scenario.sh demo         # ALWAYS switch back when done
```

The mocks record what Wrapperr sent, secrets included:
- `curl -s localhost:18281/__mock/requests?limit=5` (filter with `?path=<substring>`)
- `curl -s localhost:18281/__mock/canary-hits`: hits on `http://mock-tautulli:8080/__mock/canary/<anything>`, a ready-made SSRF/redirect target inside the compose network
- `curl -s -X POST localhost:18281/__mock/reset`
- Mock plex.tv: `localhost:18283/__mock/info` lists users and their Plex tokens (`mock-token-<id>`)

Port numbers come from `docker-test/.env` (`WR_PORT`, `MOCKT_PORT`, `MOCKP_PORT`). Check it if you are in a git worktree, where the slot shifts the ports by 10.

## Gotchas

- Do not stop or kill unrelated processes on 8282. The harness never uses that port.
- If `./ui.sh` shows a stale UI, you forgot `./up.sh` after editing `web/`. The JS is baked into the image.
- Adding a mock behaviour: edit `docker-test/mock/*.go` (stdlib only), then `./up.sh`.
- The Plex endpoint override (`PLEX_API_URL` / `PLEX_PUBLIC_URL`, flags `-plexapiurl` / `-plexpublicurl`) is dev-only and in memory only. Keep it out of `config.json` and the admin API.
