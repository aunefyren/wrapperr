#!/bin/sh
# Drives the running harness in headless Chromium: screenshots + UI checks.
# Output lands in docker-test/data/screenshots/ (PNG files + report.json).
#
#   ./ui.sh                      standard tour of every page (default)
#   ./ui.sh check                tour, exit 1 on JS errors, alert() dialogs or HTTP 5xx
#   ./ui.sh wrapped kari         one user's wrapped page (works in both auth modes)
#   ./ui.sh page /admin/users --admin
#   ./ui.sh help
#
# Options: --mobile, --name <file>, --viewport WxH, --no-full, --admin
set -eu
cd "$(dirname "$0")"
[ -f .env ] || { echo "No .env, run ./setup.sh first." >&2; exit 1; }
mkdir -p data/screenshots
set +e
docker compose --profile ui run --rm -T --build --quiet-build --quiet-pull \
	--user "$(id -u):$(id -g)" ui "$@"
status=$?
set -e
echo "Screenshots: $(pwd)/data/screenshots/"
exit $status
