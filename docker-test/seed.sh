#!/bin/sh
# Seeds the running harness through Wrapperr's own API: claims the admin
# account, points Wrapperr at the mock Tautulli, applies config.template.json,
# syncs users and warms the statistics cache. Idempotent.
#
#   ./seed.sh            (from the host; re-runs itself in a throwaway container)
set -eu

if [ "${1:-}" != "--in-container" ]; then
	cd "$(dirname "$0")"
	[ -f .env ] || { echo "No .env, run ./setup.sh first." >&2; exit 1; }
	exec docker compose --profile seed run --rm -T seed /harness/seed.sh --in-container
fi

apk add --no-cache -q tzdata >/dev/null 2>&1 || true

WR="http://wrapperr:8282/api"
ADMIN_USER="admin"
ADMIN_PASS="Password123"
PLEX_AUTH="${WR_PLEX_AUTH:-false}"

post() { # post <path> [json] [token]
	curl -sS -X POST "$WR/$1" -H 'Content-Type: application/json' \
		${3:+-H "Authorization: Bearer $3"} --data "${2:-{\}}"
}

# login_token <path> <json> <cookie>: logs in and prints the session JWT from
# the HttpOnly cookie the server sets (login bodies do not carry it).
login_token() {
	curl -sS -o /dev/null -D - -X POST "$WR/$1" -H 'Content-Type: application/json' --data "$2" \
		| tr -d '\r' | sed -n "s/^[Ss]et-[Cc]ookie: $3=\([^;][^;]*\);.*/\1/p" | head -n 1
}

echo "Waiting for Wrapperr..."
i=0
until curl -fsS -o /dev/null -X POST "$WR/get/wrapperr-version"; do
	i=$((i + 1)); [ $i -gt 60 ] && { echo "Wrapperr did not come up." >&2; exit 1; }
	sleep 2
done

# 1. Admin account
if [ "$(post get/admin-state | jq -r .data)" = "true" ]; then
	echo "Admin already exists."
else
	post create/admin "$(jq -nc --arg u "$ADMIN_USER" --arg p "$ADMIN_PASS" '{admin_username:$u, admin_password:$p}')" | jq -r '.message // .error'
fi

TOKEN=$(login_token login/admin "$(jq -nc --arg u "$ADMIN_USER" --arg p "$ADMIN_PASS" '{admin_username:$u, admin_password:$p}')" wrapperr-admin)
[ -n "$TOKEN" ] || { echo "Admin login failed (was the password changed? ./clean.sh resets)." >&2; exit 1; }

# 2. Configuration
CONFIG=$(post get/config '{}' "$TOKEN" | jq .data)
TEMPLATE=$(cat /harness/config.template.json)

YEAR=$(TZ=Europe/Oslo date +%Y)
START=$(TZ=Europe/Oslo date -d "$YEAR-01-01 00:00:00" +%s)
END=$(TZ=Europe/Oslo date -d "$YEAR-12-31 23:59:59" +%s)

post set/config "$(jq -nc --argjson t "$TEMPLATE" '{data_type:"tautulli_config", tautulli_config:$t.tautulli_config}')" "$TOKEN" | jq -r '"tautulli_config: " + (.message // .error)'

post set/config "$(jq -nc --argjson c "$CONFIG" --argjson t "$TEMPLATE" \
	--argjson start "$START" --argjson end "$END" --argjson plex "$PLEX_AUTH" '
	{data_type:"wrapperr_data", wrapperr_data: (
		($c | {use_cache, use_logs, plex_auth, basic_auth, wrapperr_root, create_share_links, timezone,
		       application_name, application_url, wrapped_start, wrapped_end, winter_theme,
		       wrapped_dynamic, wrapped_dynamic_days, trusted_proxies})
		+ $t.wrapperr_data
		+ {wrapped_start:$start, wrapped_end:$end, plex_auth:$plex}
	)}')" "$TOKEN" | jq -r '"wrapperr_data: " + (.message // .error)'

post set/config "$(jq -nc --argjson c "$CONFIG" --argjson t "$TEMPLATE" \
	'{data_type:"wrapperr_customize", wrapperr_customize:($c.wrapperr_customize + $t.wrapperr_customize)}')" "$TOKEN" \
	| jq -r '"wrapperr_customize: " + (.message // .error)'

# 3. Tautulli connection + users
post get/tautulli-connection "$(jq -nc --argjson t "$TEMPLATE" '$t.tautulli_config[0]')" "$TOKEN" \
	| jq -r '"tautulli connection: " + ((.error | strings) // (.data | tostring))'
post sync/users '{}' "$TOKEN" | jq -r '"user sync: " + (.message // .error)'
post get/users '{}' "$TOKEN" | jq -r '"users: " + ([.data[]?.user_name | select(. != "Local")] | join(", "))'

# 4. Warm the cache so the first page view is fast
echo "Warming statistics cache (first run downloads a year of mock history)..."
post get/cache-statistics '{"cache_limit":400}' "$TOKEN" | jq -r '"cache: " + (.message // .error)'

HOST=$(printf '%s' "${WR_PUBLIC_URL:-http://localhost}" | sed -E 's|^(https?://[^:/]+).*|\1|')
cat <<INFO

Seeded.
  Wrapperr:         ${WR_PUBLIC_URL:-?}        admin: $ADMIN_USER / $ADMIN_PASS  (${WR_PUBLIC_URL:-}/admin)
  Mock Tautulli:    $HOST:${MOCKT_PORT:-?}/__mock/info   (requests: /__mock/requests)
  Mock plex.tv:     $HOST:${MOCKP_PORT:-?}/__mock/info
  Plex auth mode:   $PLEX_AUTH
  Users:            demo-owner, kari, ola, astrid, retired-user (inactive), quiet (no plays);
                    emails work too (kari@test.local). Plex-only: stranger (not in Tautulli)
  Next:             ./smoke.sh   ./ui.sh   ./scenario.sh <name>   ./clean.sh
INFO
