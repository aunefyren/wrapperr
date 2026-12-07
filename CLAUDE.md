# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Wrapperr is a Go (Gin) web app that builds a "Spotify Wrapped"-style yearly summary of Plex watch history, pulled from one or more Tautulli servers. It serves a static vanilla-JS front end from `web/` with no build step.

**Read `CONTRIBUTING.md` before changing code.** It defines the target style (camelCase, shared functions, `snake_case` JSON tags kept as the API/config contract), encourages cleaning up code you touch, sets the Conventional Commit PR titles (`fix(auth): ...`, squash-merged), and lists the security rules that came out of past advisories.

**Read `STYLE_GUIDE.md` before any UI work** (`web/`: markup, CSS, copy, icons). Every UI change either follows it or updates it in the same PR. Known deviations are tracked in `STYLE_CONFLICTS.md`: mark an entry **Solved** (keep it, with what was done) when you fix it, and add one when you find a new deviation you aren't fixing.

## Commands

```sh
go build ./...                    # CI runs build, vet, test (.github/workflows/go.yml)
go vet ./...
go test ./...
go test ./files -run TestBuildLinkPathRejectsTraversal -v   # single test
go run .                          # serves :8282, state in ./config/ (created on first run)
go run . --port 9090 --plexauth true                # flags override config.json AND get persisted to it
```

`gofmt -l .` on a Windows (CRLF) working copy lists every file; run it from WSL on LF files, or check committed blobs.

### Running against realistic data: `docker-test/`

Use the `docker-test` skill / `docker-test/README.md`. In short:

```sh
cd docker-test
./up.sh [search|plexauth]   # build from the checkout, start, seed via the API (re-run after every code change)
./smoke.sh                  # API regression checks (exit code = failures)
./ui.sh check               # Playwright screenshots of all pages + data/screenshots/report.json
./scenario.sh xss           # hostile Tautulli data: xss, xss-error, traversal, malformed, redirect, slow, huge; ./scenario.sh demo to reset
./clean.sh
```

Harness ports are 18281-18283 (Wrapperr on 18282), deliberately not 8282: a local dev `./wrapperr` may be holding 8282 — don't kill it. Tall pages are also saved as viewport tiles in `data/screenshots/<name>-tiles/`; read those rather than the full-page PNG. Mocks (`docker-test/mock/`, stdlib-only Go) log every request at `/__mock/requests`, and `/__mock/canary/*` is an SSRF/redirect target.

## Architecture

Layering: `main.go` (flags, router, route groups) → `routes/` (thin Gin handlers) → `modules/` (logic + Tautulli/Plex clients) and `files/` (all persistence under `./config/`) with shared structs in `models/`.

### Configuration and state
- All state is JSON files in `./config/`: `config.json`, `admin.json` (bcrypt hash + MFA secret), `cache.json` (downloaded days), `users.json`, `links/*.json` (share links, removed 7 days after creation by `files.StartHousekeeping`), `posters/<serverHash>/<thumbID>.jpg`, `wrapperr.log`. Tests point all of these at a temp dir with `files.SetConfigDir`; the defaults (`configDefault.json`, `timezones.json`) are embedded.
- `config.json` is held in memory behind a mutex (`files/config.go`): `files.GetConfig()` returns a deep copy and `files.UpdateConfig(fn)` changes it under the lock and writes atomically (temp file + rename, `files/store.go`). Never read or write the file directly, and don't do GetConfig → modify → SaveConfig (a parallel save gets lost). `users.json`, `admin.json`, `cache.json` and `links/` have the same locked, atomic helpers (`UpdateUsers`, `UpdateAdminConfig`, `GetCacheSnapshot`/`SaveCacheSnapshot`, which drops a save if the cache was cleared meanwhile).
- On load, `config.json` runs through a migration chain keyed on `wrapperr_version` (`migrateConfig` → `migrateV0toV3_1_0`, `migrateV3_2_0toV3_3_0`, ...). Missing values are filled from `files/configDefault.json`, which also holds all the user-facing strings for the wrapped page (`wrapperr_customize`).
- The `timezone` setting lives in `utilities.Location()` (atomic, changeable from the admin page). Code that needs calendar days takes it once per request and passes it on (`WrapperrDownloadDays`, `WrapperrLoopData`); never assign `time.Local` after start-up (data race). Log timestamps come from `utilities.NewTimestampWriter`.
- The version is the literal `{{RELEASE_TAG}}` in `files/config.go`; release and Docker workflows `sed` it to the tag at build time.
- Startup flags (`parseFlags` in `main.go`) override config values only when explicitly given and are then persisted. `entrypoint.sh` maps `UPPER_SNAKE_CASE` env vars to flags (with legacy lowercase fallbacks via `pick`) and drops to `PUID:PGID`. The flag/env table is in README.md and must be updated with any new option.
- `-plexapiurl` / `-plexpublicurl` (env `PLEX_API_URL` / `PLEX_PUBLIC_URL`) are a dev-only, in-memory override of plex.tv used by the harness (`modules.SetPlexEndpoints`). They must never be persisted or settable from the admin API.

### Statistics pipeline (`modules/statistics.go`)
1. `GetWrapperStatistics` loads `cache.json` (if `use_cache`) into a slice of `WrapperrDay`.
2. `WrapperrDownloadDays` loops **one day at a time** from `wrapped_start` to `wrapped_end`, for each Tautulli server and each library in `tautulli_libraries` (comma list). It calls Tautulli `get_history` with `start_date=YYYY-MM-DD`, keeps only movie/episode/track items, drops ignored users, and converts them to `TautulliEntry` (rating keys/years are `interface{}` upstream and parsed leniently). Today's date and partially fetched days are marked incomplete so they are refreshed later. `cache_limit` caps the number of days per request (used by the admin "Caching" page).
3. `WrapperrLoopData` and friends compute per-user stats (top lists, pauses, oldest item, "viewing age", show buddy) and year-wide stats. Other users can be obfuscated per `obfuscate_other_users`.

### Identity and auth
- JWTs (`modules/authorize.go`, HS256, 3 days) are signed with `private_key` from config. The payload marks admin vs user and, for Plex users, carries the Plex auth token AES-GCM-encrypted (`pt` claim, `modules/plextoken.go`); admin JWTs also carry the admin session epoch (`ae` claim, `admin_session_epoch` in `admin.json`); a password change, MFA enable/disable or admin logout raises it (`files.EndAdminSessions`), ending every admin session without touching Plex users. Epochs start at 1 (`readAdminLocked` bumps an `admin.json` without one, `ClaimAdmin` starts there), so admin tokens without an `ae` claim (issued before v3.4.0) are refused. Rotating `private_key` ends every session of both kinds.
- Sessions are HttpOnly, `SameSite=Strict` cookies `wrapperr-admin` / `wrapperr-user` holding the raw JWT, set and cleared by the server (`middlewares/session.go`: logins, `/validate/*` refreshes them, `POST /api/logout`). Page scripts never see the token. Handlers get credentials only through `middlewares.SessionAuthorization`, which takes a Bearer header (API clients) or the cookie, the latter only for same-origin requests (`Sec-Fetch-Site`/`Origin` check). The open routes that log in, log out or claim the server (`login/admin`, `login/plex-auth`, `logout`, `create/admin`) run the same check through `middlewares.SameOriginOnly` (login CSRF). There is no CORS.
- Route groups in `main.go`: `open`, `both` (statistics, share-link creation: behaviour depends on `plex_auth`), `auth` (Plex user JWT), `admin` (admin JWT). With `basic_auth` the admin login (`POST /api/login/admin`) takes HTTP Basic instead of the form (plus `admin_mfa_code` in the body when MFA is enrolled) and issues the same cookie; no other route accepts Basic. Failed password checks are rate-limited per client IP by `middlewares.AdminAuthRateLimit`, registered on the login route and on the admin routes that re-ask for the password (`/update/admin`, `/mfa/activate`, `/mfa/disable`).
- Client IPs and HTTPS detection trust forwarding headers only from `trusted_proxies` (`utilities/proxies.go`, gin `SetTrustedProxies`). Empty means no proxy is trusted.
- **Users are keyed by the Tautulli `user_id`, which equals the Plex account ID.** With `plex_auth`, the user comes from `PlexAuthValidateToken` (plex.tv `/api/v2/user`). Without it, the searched username/email is matched against Tautulli `get_users`. Users are synced into `users.json` (`TautulliSyncUsersToWrapperr`) on each statistics request.
- Share links are named by the user ID with Plex Auth, or a UUID without it. They hold server-recomputed statistics only, and lookups are restricted by allowlist regexes in `routes/open.go` plus base-directory checks in `files/link.go`.

### Outbound calls and posters
- Tautulli URLs are built with `utilities.BuildURL` (host validation) + `url.Values`, and use `tautulliClient` (30s timeout, no redirect following). Upstream bodies are logged (API key redacted) but never returned to the client.
- Posters: statistics replies carry `thumb` + `tautulli_server_hash`. A background queue (`files/posters.go`) downloads via Tautulli `pms_image_proxy` into `config/posters/<hash>/<thumbID>.jpg`, named after the metadata ID in the thumb path (not the rating key: a show's poster and its longest-episode thumb share one rating key). The download endpoint only accepts references the server listed for a statistics page or share link. `GET /api/get/poster/:serverHash/:filename` `GET /api/get/poster/:serverHash/:filename` serves them after regex + path-containment checks. The front end retries via `POST /api/download/poster` on 404 (`posterImgTag`/`handlePosterError` in `web/js/get_stats.js`).

### Front end
- `main.go` serves `web/html/*.html` through `LoadHTMLGlob`, plus static assets. Everything is prefixed by `wrapperr_root` when set (reverse-proxy sub-path). The JS derives its API base from the page URL (`get_api_base_url`), so it works under a sub-path.
- `web/js/index.js` handles the front page. It reads `/api/get/wrapperr-version` for mode, client key and the Plex URL override, then either shows the search box or does the Plex PIN popup flow (pins are created by the browser directly against plex.tv). `web/js/get_stats.js` renders the wrapped page from `/api/get/statistics`. Admin pages each have their own JS file sharing `adminFunctions.js`/`functions.js`.
- Look and feel (palette tokens, type scale, layout, components, icon meanings, copy rules) are defined in `STYLE_GUIDE.md`. Check UI changes at desktop and mobile width with `docker-test/ui.sh`.
- Much of the older JS builds HTML strings with `innerHTML`. Untrusted values (Tautulli/Plex data, config text) must go through `escapeHtml()` (`functions.js`) or `textContent`.
- Every response carries a strict Content-Security-Policy (`middlewares/headers.go`, `script-src 'self'`), so inline `<script>` and `on*=` attributes do not run. Clickable elements use `data-action="name"` (forms `data-submit`) with arguments in `data-*`, and each page registers its handlers with `registerActions({...})` (`functions.js`). Shared admin page globals live in `adminGlobals.js`. No jQuery.

## Repo notes
- The repo stores LF (`* text=auto`), but this Windows checkout's working files may be CRLF. Keep the existing ending when editing (some files like `README.md`, `frontpage.html` are CRLF in the working copy). Shell scripts must stay LF.
- `core.filemode=false` here: new `.sh` files need `git update-index --chmod=+x` after `git add`.
- Vulnerabilities are handled through GitHub Security Advisories (the "Merge commit from fork" commits), not public issues/PRs.
