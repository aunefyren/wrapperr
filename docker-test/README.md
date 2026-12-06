# docker-test

A self-contained local harness for Wrapperr: the app built from this checkout,
a **mock Tautulli** with a year of seeded watch history, and a **mock plex.tv**
for the Plex Auth login flow. Use it for demos, UI work, regression checks and
security advisory repros. Nothing talks to the internet.

```sh
cd docker-test
./up.sh            # setup + build + start + seed   (./up.sh plexauth for Plex login mode)
./smoke.sh         # API regression checks
./ui.sh            # headless-browser screenshots of every page + report.json
./clean.sh         # stop and delete all state
```

Open the printed URL (default <http://localhost:18282>) and search for `kari`.
Admin: `admin` / `Password123` at `/admin`.

## What's running

| Service | Host port | Notes |
|---|---|---|
| `wrapperr` | 18282 | Built from `..` (uncommitted changes included). Config volume: `data/wrapperr/config/` |
| `mock-tautulli` | 18281 | Tautulli API v2 double: `status`, `get_users`, `get_history`, `pms_image_proxy` |
| `mock-plex` | 18283 | plex.tv double: PINs, `/api/v2/user`, a fake sign-in page at `/auth` |

The ports are off Wrapperr's default 8282 so a `go run .` dev instance can run
next to the harness. Each checkout gets its own compose project and port
slot (`18280 + 10n`), so parallel checkouts don't collide: `setup.sh` skips
slots recorded by other git worktrees and slots whose ports another compose
project publishes or something else listens on (separate clones included).

The mocks are a tiny stdlib-only Go program in `mock/`, one image with
`MOCK_MODE=tautulli|plex`.

## Seeded data

All names are fictional. The history is generated per calendar day from a fixed
seed, so a given date always has the same plays. Restarting the mock never
disagrees with Wrapperr's cache.

| User | Profile |
|---|---|
| `demo-owner` | Server owner, movies and shows |
| `kari` | Show binger. Shares a top show with `ola` and `demo-owner`, so "show buddy" fires |
| `ola` | Mostly movies |
| `astrid` | Music (Plexamp) |
| `retired-user` | `is_active: 0` in Tautulli |
| `quiet` | No plays at all |
| `stranger` | Exists on mock plex.tv only, not in Tautulli |

Email addresses are `<user>@test.local`. Libraries: 1 = movies, 2 = shows,
3 = music. The catalogue has pre-1950/1975/2000 movies, long pauses and partial
watches, so the odd-case texts in `files/configDefault.json` show up.

## Modes

```sh
./up.sh search     # default: username/email search box
./up.sh plexauth   # "Sign in using Plex" opens the mock's sign-in page; pick a user
```

Plex Auth mode starts Wrapperr with `PLEX_API_URL` / `PLEX_PUBLIC_URL`
(flags `-plexapiurl` / `-plexpublicurl`). This development-only override of the
plex.tv endpoints lives in memory only. It is never written to `config.json`,
and the admin API cannot set it. Set `MOCK_PLEX_AUTO_APPROVE=kari` in `.env` to
approve every PIN without clicking.

## Scenarios (hostile/odd Tautulli responses)

The mock picks its behaviour from the **Tautulli API key**. Switch with:

```sh
./scenario.sh          # list
./scenario.sh xss      # sets the key in Wrapperr, clears its cache, resets the mock request log
./scenario.sh demo     # back to normal
```

| Key | Behaviour |
|---|---|
| `demo` | Normal data |
| `empty` | Users, no history |
| `xss` | HTML/JS payloads in friendly names and every title field |
| `xss-error` | Every command fails with an HTML/JS payload in Tautulli's `message` |
| `traversal` | `../`, absolute URLs and odd rating keys in `thumb` / `rating_key` |
| `malformed` | Non-JSON 200 for `status`. HTML 500 echoing the API key elsewhere (redaction checks) |
| `redirect` | 302 to `/__mock/canary/redirect` (redirect-following checks) |
| `slow` | Sleeps past Wrapperr's 30s client timeout (`MOCK_SLOW_SECONDS`) |
| `huge` | 20k-row `get_history` pages |

You can also type the key in `/admin/tautulli`.

## Inspecting what Wrapperr sent

Both mocks record every request, secrets included:

```sh
curl -s localhost:18281/__mock/requests?limit=5 | jq          # filter: ?path=pms_image_proxy
curl -s localhost:18281/__mock/canary-hits | jq                # hits on /__mock/canary/*
curl -s -X POST localhost:18281/__mock/reset
curl -s localhost:18283/__mock/info | jq                       # users, Plex tokens, scenarios
```

`http://mock-tautulli:8080/__mock/canary/<anything>` is a handy SSRF target
from inside the compose network. Example repro:

```sh
./scenario.sh redirect
# The login sets an HttpOnly cookie; keep it in a cookie jar.
curl -s -c /tmp/wr.jar -XPOST localhost:18282/api/login/admin -d '{"admin_username":"admin","admin_password":"Password123"}'
curl -s -b /tmp/wr.jar -XPOST localhost:18282/api/get/tautulli-connection \
  -d '{"tautulli_ip":"mock-tautulli","tautulli_port":8080,"tautulli_apikey":"redirect"}'
curl -s localhost:18281/__mock/canary-hits | jq length    # 0: the redirect was not followed
./scenario.sh demo
```

## Screenshots and UI checks (`ui.sh`)

`ui.sh` runs headless Chromium (Playwright, in a container) against the harness:

```sh
./ui.sh                         # tour: front page, wrapped (desktop + mobile), empty user, share link, all admin pages
./ui.sh check                   # same, exits 1 on JS errors, alert()/confirm() dialogs, failed or 5xx requests
./ui.sh wrapped ola             # one user's wrapped page (does the Plex popup login in plexauth mode)
./ui.sh wrapped kari --mobile
./ui.sh page /admin/users --admin
./ui.sh page "/?hash=<share id>"
./ui.sh help
```

Output goes to `data/screenshots/`:

- `<name>.png`: full page (or viewport with `--no-full`).
- `<name>-tiles/NN.png`: viewport-sized slices of tall pages, read top to bottom. Each tile is taken after scrolling there, so the wrapped page's section colours show as a user sees them.
  The wrapped page is 10-20k px tall, so use these to actually read it.
- `report.json`: per page, the URL, console errors, page errors, **dialogs**
  (an XSS payload that fires shows up here), and failed requests.

## Typical loops

```sh
# After changing Go/JS code
./up.sh && ./smoke.sh && ./ui.sh check

# Advisory: does payload X execute?
./scenario.sh xss && ./ui.sh check && jq '.pages[].dialogs' data/screenshots/report.json

# Start over
./clean.sh && ./up.sh
```

## Files

| File | Purpose |
|---|---|
| `up.sh` | setup (if needed) + `docker compose up --build --wait` + seed |
| `setup.sh` | Writes `.env` (project name, port slot, auth mode), creates `data/` |
| `seed.sh` | Claims admin, configures Tautulli and settings via the API, syncs users, warms cache. Idempotent |
| `config.template.json` | Settings `seed.sh` applies on top of Wrapperr's defaults |
| `smoke.sh` | API checks. Exit code = number of failures |
| `scenario.sh` | Switch mock scenario |
| `ui.sh`, `ui/` | Playwright screenshots and UI checks |
| `clean.sh` | `down` + delete `data/` (keeps `.env`) |
| `mock/` | Tautulli + plex.tv doubles (Go, no dependencies) |

Helper scripts run in throwaway containers on the compose network, so the host
needs only Docker and a POSIX shell (no curl/jq/node). Credentials here are
test-only.
