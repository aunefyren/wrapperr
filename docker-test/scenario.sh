#!/bin/sh
# Switches the mock Tautulli scenario by changing Wrapperr's Tautulli API key
# (the mock picks its behaviour from the key) and clears Wrapperr's cache.
#
#   ./scenario.sh            list scenarios
#   ./scenario.sh xss        switch to the XSS payload data set
#   ./scenario.sh demo       back to normal
set -eu

if [ "${1:-}" != "--in-container" ]; then
	cd "$(dirname "$0")"
	[ -f .env ] || { echo "No .env, run ./setup.sh first." >&2; exit 1; }
	exec docker compose --profile seed run --rm -T seed /harness/scenario.sh --in-container "$@"
fi
shift

WR="http://wrapperr:8282/api"
INFO=$(curl -sS http://mock-tautulli:8080/__mock/info)

if [ -z "${1:-}" ]; then
	echo "Scenarios (mock Tautulli API keys):"
	printf '%s' "$INFO" | jq -r '.scenarios[] | "  \(.Key)\t\(.Description)"'
	exit 0
fi

KEY="$1"
printf '%s' "$INFO" | jq -e --arg k "$KEY" '[.scenarios[].Key] | index($k) != null' >/dev/null \
	|| { echo "Unknown scenario '$KEY'. Run ./scenario.sh to list them." >&2; exit 2; }

post() { curl -sS -X POST "$WR/$1" -H 'Content-Type: application/json' ${3:+-H "Authorization: Bearer $3"} --data "$2"; }
# login_token <path> <json> <cookie>: logs in and prints the session JWT from
# the HttpOnly cookie the server sets (login bodies do not carry it).
login_token() {
	curl -sS -o /dev/null -D - -X POST "$WR/$1" -H 'Content-Type: application/json' --data "$2" \
		| tr -d '\r' | sed -n "s/^[Ss]et-[Cc]ookie: $3=\([^;][^;]*\);.*/\1/p" | head -n 1
}

TOKEN=$(login_token login/admin '{"admin_username":"admin","admin_password":"Password123"}' wrapperr-admin)
[ -n "$TOKEN" ] || { echo "Admin login failed; run ./seed.sh first." >&2; exit 1; }

CONFIG=$(post get/config '{}' "$TOKEN" | jq .data)
post set/config "$(jq -nc --argjson c "$CONFIG" --arg k "$KEY" \
	'{data_type:"tautulli_config", clear_cache:true, tautulli_config:($c.tautulli_config | map(.tautulli_apikey = $k))}')" "$TOKEN" \
	| jq -r '.message // .error'
curl -sS -X POST http://mock-tautulli:8080/__mock/reset >/dev/null
echo "Scenario: $KEY (cache cleared, mock request log reset)"
