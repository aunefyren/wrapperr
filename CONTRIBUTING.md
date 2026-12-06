# Contributing to Wrapperr

Wrapperr has been around since the PHP days and has had many contributors, so
the code base mixes several styles. This document describes **the style we are
moving towards**. New code follows it, and touched code may be brought in line
with it (see [Leave it better](#leave-it-better)).

User-facing documentation (installation, configuration, Docker, TLS) lives in
the [Wiki](https://github.com/aunefyren/wrapperr/wiki). This file covers working
on the code.

## Getting started

- Go version: see `go.mod` (CI and the Dockerfile use the same major version).
- Run locally: `go run .` serves on port 8282 with state in `./config/`.
- Run against realistic data: [`docker-test/`](docker-test/README.md) runs Wrapperr
  from your checkout against a mock Tautulli and plex.tv, with seeded data:

  ```sh
  cd docker-test && ./up.sh && ./smoke.sh && ./ui.sh check
  ```

Before opening a PR, these must pass (CI runs the first three):

```sh
gofmt -l .        # no output
go vet ./...
go test ./...
cd docker-test && ./up.sh && ./smoke.sh   # for changes to routes, modules or web/
```

Line endings: the repository stores LF (`.gitattributes` has `* text=auto`).
On a Windows checkout with CRLF working files, `gofmt -l` lists every file.
Run it in WSL/Linux, or set `git config core.autocrlf input`. Shell scripts
must be LF, because they run inside Linux containers.

## Repository layout

| Path | Contents |
|---|---|
| `main.go` | Startup, flags, router and route registration |
| `routes/` | Gin handlers: parse the request, call `modules`/`files`, write the response. Keep them thin |
| `modules/` | Logic and external services (Tautulli, Plex, statistics, auth tokens) |
| `files/` | Everything that reads or writes `./config/` (config, admin, cache, users, links, posters, logs) |
| `models/` | Structs for config, API requests and replies, and Tautulli/Plex payloads |
| `middlewares/` | Gin middleware (authorization) |
| `utilities/` | Small shared helpers (URL building, hashing, log sanitising, origin IP) |
| `web/` | Static front end: HTML templates, vanilla JS, CSS, assets |
| `docker-test/` | Local test/demo harness with mocks |

## Code style

### Go

- **Naming: `camelCase` for locals and unexported identifiers, `PascalCase`
  for exported ones**, following [Effective Go](https://go.dev/doc/effective_go#names).
  Older code uses `snake_case` (`url_string`, `body_reply`, `config_payload`). Don't add more.
  - Initialisms stay upper case: `userID`, `apiURL`, `plexAPIBase`, `TautulliIP`.
  - Functions are named for what they do, prefixed with their area where that
    helps: `TautulliGetUsers`, `PlexAuthValidateToken`, `GetPosterPath`.
- **JSON tags stay `snake_case`.** They are the API and `config.json` contract.
  Never rename a tag without a migration (see [Config changes](#config-changes)).
- **Share, don't copy.** If you write the same block a second time, make it a
  function. Put it in `utilities/` if it is generic, or in the relevant
  `modules/`/`files/` package if not. Examples that already exist:
  `utilities.BuildURL`, `utilities.SanitizeLogValue`, `utilities.GetOriginIPString`.
  The Tautulli request/response handling in `modules/tautulli.go` is a known
  copy-paste hot spot. Consolidate it when you work there.
- **Errors:** return `error` values and wrap them with context
  (`fmt.Errorf("loading users: %w", err)`). Handlers decide the HTTP status
  and the user-facing message.
- **Logging:** use the standard `log` package. Pass user- or upstream-controlled
  values through `utilities.SanitizeLogValue` and never log secrets (API
  keys, tokens, passwords). Redact them like `modules/tautulli.go` does.
- **HTTP clients:** use a client with a timeout that does not follow redirects
  (see `tautulliClient`). Never `http.DefaultClient` for new code.
- Comments explain *why*, especially for security checks. Remove commented-out code.
- Use `os`/`io` instead of the deprecated `io/ioutil`.

### HTTP API

- Routes live under `/api` and are registered in `main.go` in one of the
  groups `open`, `both`, `auth` (Plex user) or `admin`. Pick the narrowest one.
- Bind input into a struct from `models/` with `context.ShouldBindJSON`, then
  validate it before use.
- Responses: `{"error": "<message>"}` with a fitting status code on failure,
  and `{"message": "...", "data": ...}` on success. Use `models` reply
  structs when the shape is shared.
- Error messages sent to the client are generic. Details go to the log.
  **Never reflect upstream response bodies** (Tautulli, Plex) back to the caller.

### Front end (`web/`)

- Vanilla JS and HTML templates, no build step. Keep it that way unless agreed otherwise.
- **Follow [`STYLE_GUIDE.md`](STYLE_GUIDE.md)** for anything visible: colours
  (tokens only), type, layout, components, icons and wording. If a change
  needs something the guide doesn't cover, or deliberately departs from it,
  update the guide in the same PR. Known deviations are listed in
  [`STYLE_CONFLICTS.md`](STYLE_CONFLICTS.md). When you fix one, mark it
  solved there instead of deleting it.
- **Never put untrusted data into `innerHTML`.** Use `textContent`, or
  `escapeHtml()` (`web/js/functions.js`) when building markup. Untrusted means
  anything from Tautulli, Plex, users or config text. Much of the older code
  builds HTML strings directly. Fix that when you touch it.
- **No inline script.** The Content-Security-Policy (`middlewares/headers.go`)
  only runs script files, so `<script>` blocks, `onclick=`/`onsubmit=` and other
  `on*` attributes, and `javascript:` URLs do nothing. Give the element a
  `data-action` (or a form a `data-submit`) and register the function with
  `registerActions` (`web/js/functions.js`), passing arguments in `data-*`
  attributes.
- Sessions live in HttpOnly cookies set by the server. Page scripts never read
  or send the token; same-origin requests carry the cookie by themselves.
- `camelCase` for new functions and variables (older code uses `snake_case`).
- Shared helpers go in `web/js/functions.js` instead of being copied between pages.
- After UI changes, check them with `docker-test/ui.sh check` and look at the screenshots, at desktop and mobile width (`--mobile`).

### Shell and Docker

- POSIX `sh` (not bash) for `entrypoint.sh` and the `docker-test` scripts.
- New settings get a startup flag in `main.go` plus an `UPPER_SNAKE_CASE`
  environment variable in `entrypoint.sh` (using `pick`). Document both in the README table.

## Leave it better

Because the code base is inconsistent, **you are encouraged to clean up code
you are already working in**:

- rename variables to `camelCase` and give them clearer names
- extract repeated blocks into shared functions
- replace `ioutil`, `http.DefaultClient`, and unescaped `innerHTML` usage
- delete dead or commented-out code

Ground rules:

- Stay close to the code your change touches. Don't reformat unrelated packages in the same PR.
- Cleanups must not change behaviour, the JSON/API contract or the on-disk format.
- For larger refactors, use a separate `refactor:` commit or PR so the
  functional change stays easy to review.

## Config changes

`config.json` is versioned by `wrapperr_version` and upgraded by the migration
chain in `files/config.go`.

- New fields: add them to the struct in `models/` and to
  `files/configDefault.json`. Missing values are filled from the defaults on load.
- Renamed, removed or restructured fields: add a migration step (see
  `migrateV3_2_0toV3_3_0`) and a test.
- The in-memory config is guarded by a mutex: read it with `files.GetConfig()`
  (returns a copy) and change it with `files.UpdateConfig(func(*config) error)`,
  which applies the change under the lock. Reading a copy and writing it back
  with `files.SaveConfig()` loses changes saved in between (it once undid the
  private key rotation). The other stores work the same way:
  `files.UpdateUsers`, `files.UpdateAdminConfig`, and `files.GetCacheSnapshot` /
  `files.SaveCacheSnapshot` for the cache. Never read or write
  `config.json` directly.
- Development-only settings (such as the Plex endpoint override) must not be
  stored in `config.json` or settable through the admin API.

## Security-sensitive code

Wrapperr calls servers that admins configure (Tautulli) and serves files from
disk, so these rules come from real advisories:

- Build outbound URLs with `utilities.BuildURL` and `url.Values`. Never use string concatenation.
- Validate path segments from requests against an allowlist regex *and* check
  that the resolved path stays inside its base directory (see `routes/open.go`
  poster/share-link handlers, and `files.GetPosterPath`).
- Routes authenticate with `middlewares.SessionAuthorization` (session cookie,
  or a Bearer header for API clients), never by reading `Authorization` or the
  cookie directly. HTTP Basic is only accepted by the admin login, which also
  asks for the MFA code. Register `middlewares.AdminAuthRateLimit` on any new
  route that checks a password.
- Open routes that set or clear a session, or change server state without a
  session, get `middlewares.SameOriginOnly` (login CSRF).
- Client IPs come from `context.ClientIP()`, which honours forwarding headers
  only from `trusted_proxies`.
- Don't follow redirects from upstream services, and don't echo their responses to clients.
- Escape all untrusted output in the front end.
- The harness has hostile scenarios for checking these: `docker-test/scenario.sh`
  (`xss`, `traversal`, `redirect`, `malformed`, ...).

**Do not open public issues or PRs for vulnerabilities.** Report them through
[GitHub Security Advisories](https://github.com/aunefyren/wrapperr/security/advisories/new).

## Tests

- Unit tests sit next to the code (`*_test.go`) and use the standard `testing` package.
- Every bug fix should come with a test that fails without it, if feasible.
  Security fixes always need one.
- Cover parsing, URL/path building, migrations and auth decisions with unit
  tests. Cover end-to-end behaviour with `docker-test/smoke.sh`. Add a check
  there when you add or change an API route.

## Commits and pull requests

PRs are squash-merged, so **the PR title becomes the commit message**. Use
[Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<optional scope>): <short summary in the imperative, lower case>
```

| Type | Use for |
|---|---|
| `feat` | New user-facing functionality |
| `fix` | Bug fixes, including security fixes |
| `refactor` | Code changes with no behaviour change (renames, shared functions) |
| `perf` | Performance improvements |
| `test` | Adding or fixing tests only |
| `docs` | README, Wiki pointers, this file, code comments |
| `build` | Dockerfile, dependencies, Go version |
| `ci` | GitHub workflows |
| `chore` | Anything else (housekeeping) |

Scopes are optional. Use the area of the code: `auth`, `admin`, `config`,
`tautulli`, `plex`, `stats`, `posters`, `links`, `ui`, `docker`,
`docker-test`, `deps`.

Examples:

```
fix(auth): reject admin tokens on the statistics endpoint
feat(posters): add posters to the top users list
refactor(tautulli): share request handling between API calls
build(deps): bump gin to 1.11
```

Mark breaking changes with `!` (`feat(config)!: ...`) and describe the
migration in the PR.

A PR should:

- do one thing (a cleanup in the touched code is fine, see above)
- explain *what* and *why*, and how it was tested
- include screenshots for UI changes (`docker-test/ui.sh` produces them)
- update the README flag table or Wiki when behaviour or settings change

## Releases

Versions come from the GitHub release tag. The workflows replace the
`{{RELEASE_TAG}}` placeholder in `files/config.go` at build time. Don't
hard-code a version anywhere else.

Docker images:

- **Releases** (`docker-image.yml`): publishing a GitHub release pushes
  `:<tag>` and `:latest` to Docker Hub and GHCR.
- **Beta** (`docker-image-beta.yml`): an hourly job publishes `:beta` and
  `:beta-<short sha>` from `main`. It only builds when `main` moved since the
  commit the current `:beta` was built from (its `org.opencontainers.image.revision`
  label), the change touches more than docs/Markdown/`docker-test/`, and the Go
  workflow passed for that commit. Use "Run workflow" (optionally with
  *force*) to build sooner.
