#!/bin/sh
# API-level regression checks against a seeded harness. Exit code = failures.
#
#   ./smoke.sh            (from the host; re-runs itself in a throwaway container)
set -u

if [ "${1:-}" != "--in-container" ]; then
	cd "$(dirname "$0")"
	[ -f .env ] || { echo "No .env, run ./setup.sh first." >&2; exit 1; }
	exec docker compose --profile seed run --rm -T seed /harness/smoke.sh --in-container
fi

WR="http://wrapperr:8282/api"
MT="http://mock-tautulli:8080"
MP="http://mock-plex:8080"
PLEX_AUTH="${WR_PLEX_AUTH:-false}"
FAILS=0

pass() { echo "PASS  $1"; }
fail() { echo "FAIL  $1${2:+ :: $2}"; FAILS=$((FAILS + 1)); }
check() { # check <name> <jq filter that must be true> <json>
	if printf '%s' "$3" | jq -e "$2" >/dev/null 2>&1; then pass "$1"; else fail "$1" "$(printf '%s' "$3" | head -c 300)"; fi
}
# post <path> [json] [auth]: auth is "jar:<cookie file>" (a browser session)
# or an Authorization header value (an API client).
post() {
	case "${3:-}" in
		jar:*) curl -sS -X POST "$WR/$1" -H 'Content-Type: application/json' -b "${3#jar:}" --data "${2:-{\}}" ;;
		*) curl -sS -X POST "$WR/$1" -H 'Content-Type: application/json' ${3:+-H "Authorization: $3"} --data "${2:-{\}}" ;;
	esac
}
# jar_token <cookie file> <name>: the value of a cookie in a curl cookie jar.
jar_token() { awk -v n="$2" '$6 == n { print $7 }' "$1" | tail -n 1; }

TMP=$(mktemp -d)
ADMIN_JAR="$TMP/admin.jar"
LOGIN=$(curl -sS -D "$TMP/login.headers" -c "$ADMIN_JAR" -X POST "$WR/login/admin" -H 'Content-Type: application/json' \
	--data '{"admin_username":"admin","admin_password":"Password123"}')
ADMIN="jar:$ADMIN_JAR"
TOKEN=$(jar_token "$ADMIN_JAR" wrapperr-admin)

# Sessions live in HttpOnly cookies: the login body must not carry the JWT.
check "admin login sets no token in the body" '.error == false and .data == null' "$LOGIN"
if grep -i '^set-cookie: wrapperr-admin=' "$TMP/login.headers" | grep -qi 'httponly' \
	&& grep -i '^set-cookie: wrapperr-admin=' "$TMP/login.headers" | grep -qi 'samesite=strict'; then
	pass "admin session cookie is HttpOnly and SameSite=Strict"
else
	fail "admin session cookie is HttpOnly and SameSite=Strict" "$(grep -i '^set-cookie' "$TMP/login.headers" | head -c 300)"
fi
[ -n "$TOKEN" ] && pass "admin session cookie stored" || fail "admin session cookie stored"

check "wrapperr reports configured" '.wrapperr_configured == true' "$(post get/wrapperr-version)"
check "admin config needs auth" '.error != null' "$(post get/config)"
# The harness runs with basic_auth off: no token without credentials, and a
# correct Basic header is still refused (it would skip MFA).
check "admin login without credentials gives no token" '.data == null and .error != null' "$(post login/admin '{}')"
check "basic auth refused when disabled" '.error != null' \
	"$(post get/config '{}' "Basic $(printf 'admin:Password123' | base64)")"
check "admin can read config" '.data.tautulli_config[0].tautulli_ip == "mock-tautulli"' "$(post get/config '{}' "$ADMIN")"
check "bearer header works for API clients" '.data.tautulli_config != null' "$(post get/config '{}' "Bearer $TOKEN")"
check "lowercase bearer scheme accepted" '.data.tautulli_config != null' "$(post get/config '{}' "bearer $TOKEN")"
check "session cookie refused on a cross-site request" '.error != null' \
	"$(curl -sS -X POST "$WR/get/config" -H 'Content-Type: application/json' -H 'Sec-Fetch-Site: cross-site' -b "$ADMIN_JAR" --data '{}')"
check "session cookie refused from a foreign origin" '.error != null' \
	"$(curl -sS -X POST "$WR/get/config" -H 'Content-Type: application/json' -H 'Origin: https://evil.test' -b "$ADMIN_JAR" --data '{}')"
# Login, logout and admin creation refuse cross-site browser requests (login CSRF).
check "admin login refused from another site" '.error == "Cross-site request refused."' \
	"$(curl -sS -X POST "$WR/login/admin" -H 'Content-Type: text/plain' -H 'Sec-Fetch-Site: cross-site' \
		--data '{"admin_username":"admin","admin_password":"Password123"}')"
check "plex auth login refused from another site" '.error == "Cross-site request refused."' \
	"$(curl -sS -X POST "$WR/login/plex-auth" -H 'Content-Type: text/plain' -H 'Origin: https://evil.example' --data '{"id":1,"code":"x"}')"
check "admin session cookie not accepted as a user session" '.error != null' "$(post validate/plex-auth '{}' "$ADMIN")"
# The JWT signing key and Tautulli API keys never leave the server.
check "admin config hides secrets" '(.data.private_key // "") == "" and all(.data.tautulli_config[]; .tautulli_apikey == "********")' \
	"$(post get/config '{}' "$ADMIN")"
check "masked key tests the stored server" '.data == true' \
	"$(post get/tautulli-connection '{"tautulli_ip":"mock-tautulli","tautulli_port":8080,"tautulli_apikey":"********"}' "$ADMIN")"
check "masked key is refused for a new address" '.error != null' \
	"$(post get/tautulli-connection '{"tautulli_ip":"mock-plex","tautulli_port":8080,"tautulli_apikey":"********"}' "$ADMIN")"
check "tautulli connection test" '.data == true' \
	"$(post get/tautulli-connection '{"tautulli_ip":"mock-tautulli","tautulli_port":8080,"tautulli_apikey":"demo"}' "$ADMIN")"
check "tautulli bad key is rejected" '.error != null' \
	"$(post get/tautulli-connection '{"tautulli_ip":"mock-tautulli","tautulli_port":8080,"tautulli_apikey":"wrong"}' "$ADMIN")"
check "users synced" '[.data[].user_name] | index("kari") != null' "$(post get/users '{}' "$ADMIN")"

if [ "$PLEX_AUTH" = "true" ]; then
	# Plex Auth: PIN on the mock, approve it as kari, trade it in at Wrapperr.
	PIN=$(curl -sS -X POST "$MP/api/v2/pins" -d 'strong=true&X-Plex-Client-Identifier=smoke')
	CODE=$(printf '%s' "$PIN" | jq -r .code); ID=$(printf '%s' "$PIN" | jq -r .id)
	curl -sS -X POST "$MP/__mock/plex/approve" -d "{\"code\":\"$CODE\",\"username\":\"kari\"}" >/dev/null
	USER_JAR="$TMP/user.jar"
	PLEX_LOGIN=$(curl -sS -c "$USER_JAR" -X POST "$WR/login/plex-auth" -H 'Content-Type: application/json' --data "{\"id\":$ID,\"code\":\"$CODE\"}")
	check "plex auth login sets no token in the body" '.error == false and .data == null' "$PLEX_LOGIN"
	USER_TOKEN=$(jar_token "$USER_JAR" wrapperr-user)
	[ -n "$USER_TOKEN" ] && pass "plex auth login" || fail "plex auth login"
	# The Plex token is encrypted inside the JWT, not readable claims.
	CLAIMS=$(printf '%s' "$USER_TOKEN" | cut -d. -f2 | tr '_-' '/+')
	while [ $(( ${#CLAIMS} % 4 )) -ne 0 ]; do CLAIMS="$CLAIMS="; done
	if printf '%s' "$CLAIMS" | base64 -d 2>/dev/null | grep -q 'mock-token-'; then
		fail "plex token is not readable in the session JWT"
	else
		pass "plex token is not readable in the session JWT"
	fi
	USER_AUTH="jar:$USER_JAR"
	check "plex session validates" '.error != true and .message != null' "$(post validate/plex-auth '{}' "$USER_AUTH")"
	check "statistics need plex login" '.error != null' "$(post get/statistics '{}')"
	STATS=$(post get/statistics '{}' "$USER_AUTH")
	LINK=$(post create/share-link '{"data":{}}' "$USER_AUTH")
else
	USER_AUTH=""
	STATS=$(post get/statistics '{"plex_identity":"kari"}')
	check "unknown user is rejected" '.error != null' "$(post get/statistics '{"plex_identity":"nobody"}')"
	check "lookup by email works" '.user.name == "kari"' "$(post get/statistics '{"plex_identity":"kari@test.local"}')"
	LINK=$(post create/share-link "$(printf '%s' "$STATS" | jq -c '{data:{user:{id:.user.id, name:.user.name}}}')")
fi

check "statistics for kari" '.user.name == "kari" and .error != true' "$STATS"
check "kari has show stats" '.user.user_shows.data.shows_duration[0] != null' "$STATS"
check "kari has a show buddy" '.user.user_shows.data.show_buddy.error == false' "$STATS"
check "year stats present" '.year_stats.year_shows.error == false and .year_stats.year_users.error == false' "$STATS"
# Year top lists are seen by every user: no viewer name, ID, play time or
# played episode/track may ride along with a title (GHSA-67hh-4vgc-wxx5).
YEAR_LISTS='[.year_stats.year_movies.data, .year_stats.year_shows.data, .year_stats.year_music.data | to_entries[] | select(.value | type == "array") | .value[]]'
check "year top lists carry no viewer data" "($YEAR_LISTS | length > 0) and all($YEAR_LISTS[]; .user == \"\" and .friendly_name == \"\" and .user_id == 0 and .row_id == 0 and .date == 0 and .full_title == \"\")" "$STATS"

# Every statistics request syncs users.json and records the visit. Parallel
# requests used to read each other's half-written file and fail with 500.
if [ "$PLEX_AUTH" = "true" ]; then STATS_BODY='{}'; else STATS_BODY='{"plex_identity":"kari"}'; fi
for i in 1 2 3 4 5 6 7 8 9 10 11 12; do
	case "$USER_AUTH" in
		jar:*) curl -s -o /dev/null -w '%{http_code}\n' -X POST "$WR/get/statistics" -H 'Content-Type: application/json' -b "${USER_AUTH#jar:}" --data "$STATS_BODY" >"$TMP/parallel.$i" & ;;
		*) curl -s -o /dev/null -w '%{http_code}\n' -X POST "$WR/get/statistics" -H 'Content-Type: application/json' --data "$STATS_BODY" >"$TMP/parallel.$i" & ;;
	esac
done
wait
PARALLEL_FAILED=$(cat "$TMP"/parallel.* | grep -vc '^200$')
[ "$PARALLEL_FAILED" -eq 0 ] && pass "12 parallel statistics requests succeed" \
	|| fail "12 parallel statistics requests succeed" "$PARALLEL_FAILED failed: $(cat "$TMP"/parallel.* | tr '\n' ' ')"

HASH=$(printf '%s' "$LINK" | jq -r .data)
check "share link created" '.data | type == "string" and length > 10' "$LINK"
check "share link opens" '.content.data.user.name == "kari"' "$(post get/share-link "{\"hash\":\"$HASH\"}")"
check "bogus share link rejected" '.error != null' "$(post get/share-link '{"hash":"../../config/config"}')"

# Posters are fetched from Tautulli in the background after a statistics
# request, then served by Wrapperr from disk, named after the thumb's
# metadata ID.
POSTER=$(printf '%s' "$STATS" | jq -r '.user.user_movies.data.movies_duration[0] | "\(.tautulli_server_hash)/\(.thumb | capture("/library/metadata/(?<id>[0-9]+)/thumb").id).jpg"')
i=0
until curl -fsS -o /dev/null "$WR/get/poster/$POSTER"; do
	i=$((i + 1)); [ $i -gt 15 ] && break; sleep 1
done
[ $i -le 15 ] && pass "poster served ($POSTER)" || fail "poster served" "$POSTER"
for p in "..%2f..%2fconfig/config.json" "x/..%2f..%2fconfig.json" "..%5c..%5cconfig/config.json"; do
	code=$(curl -s -o /dev/null -w '%{http_code}' "$WR/get/poster/$p")
	[ "$code" -ge 400 ] && pass "poster traversal blocked ($p -> $code)" || fail "poster traversal blocked" "$p -> $code"
done

# Pages carry a strict Content-Security-Policy: scripts only from Wrapperr.
CSP=$(curl -sS -o /dev/null -D - "${WR%/api}/" | tr -d '\r' | sed -n 's/^[Cc]ontent-[Ss]ecurity-[Pp]olicy: //p')
case "$CSP" in
	*"script-src 'self';"*) pass "front page has a strict CSP" ;;
	*) fail "front page has a strict CSP" "$CSP" ;;
esac

# Logging out clears the cookie (on a copy of the jar, so the session above
# is left alone).
cp "$ADMIN_JAR" "$TMP/logout.jar"
curl -sS -o /dev/null -b "$TMP/logout.jar" -c "$TMP/logout.jar" -X POST "$WR/logout" -H 'Content-Type: application/json' --data '{"session":"admin"}'
check "logout ends the admin session" '.error != null' "$(post get/config '{}' "jar:$TMP/logout.jar")"
rm -rf "$TMP"

echo
[ "$FAILS" -eq 0 ] && echo "All smoke checks passed." || echo "$FAILS smoke check(s) failed."
exit "$FAILS"
