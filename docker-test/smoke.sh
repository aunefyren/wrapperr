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
post() { curl -sS -X POST "$WR/$1" -H 'Content-Type: application/json' ${3:+-H "Authorization: $3"} --data "${2:-{\}}"; }

TOKEN=$(post login/admin '{"admin_username":"admin","admin_password":"Password123"}' | jq -r .data)
ADMIN="Bearer $TOKEN"

check "wrapperr reports configured" '.wrapperr_configured == true' "$(post get/wrapperr-version)"
check "admin config needs auth" '.error != null' "$(post get/config)"
# The harness runs with basic_auth off: no token without credentials, and a
# correct Basic header is still refused (it would skip MFA).
check "admin login without credentials gives no token" '.data == null and .error != null' "$(post login/admin '{}')"
check "basic auth refused when disabled" '.error != null' \
	"$(post get/config '{}' "Basic $(printf 'admin:Password123' | base64)")"
check "admin can read config" '.data.tautulli_config[0].tautulli_ip == "mock-tautulli"' "$(post get/config '{}' "$ADMIN")"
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
	USER_TOKEN=$(post login/plex-auth "{\"id\":$ID,\"code\":\"$CODE\"}" | jq -r .data)
	[ -n "$USER_TOKEN" ] && [ "$USER_TOKEN" != "null" ] && pass "plex auth login" || fail "plex auth login"
	USER_AUTH="Bearer $USER_TOKEN"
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

HASH=$(printf '%s' "$LINK" | jq -r .data)
check "share link created" '.data | type == "string" and length > 10' "$LINK"
check "share link opens" '.content.data.user.name == "kari"' "$(post get/share-link "{\"hash\":\"$HASH\"}")"
check "bogus share link rejected" '.error != null' "$(post get/share-link '{"hash":"../../config/config"}')"

# Posters are fetched from Tautulli in the background after a statistics
# request, then served by Wrapperr from disk.
POSTER=$(printf '%s' "$STATS" | jq -r '.user.user_movies.data.movies_duration[0] | "\(.tautulli_server_hash)/\(.rating_key).jpg"')
i=0
until curl -fsS -o /dev/null "$WR/get/poster/$POSTER"; do
	i=$((i + 1)); [ $i -gt 15 ] && break; sleep 1
done
[ $i -le 15 ] && pass "poster served ($POSTER)" || fail "poster served" "$POSTER"
for p in "..%2f..%2fconfig/config.json" "x/..%2f..%2fconfig.json" "..%5c..%5cconfig/config.json"; do
	code=$(curl -s -o /dev/null -w '%{http_code}' "$WR/get/poster/$p")
	[ "$code" -ge 400 ] && pass "poster traversal blocked ($p -> $code)" || fail "poster traversal blocked" "$p -> $code"
done

echo
[ "$FAILS" -eq 0 ] && echo "All smoke checks passed." || echo "$FAILS smoke check(s) failed."
exit "$FAILS"
