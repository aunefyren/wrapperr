#!/bin/sh
# Prepares docker-test/ for `docker compose up`. Safe to re-run.
#
#   ./setup.sh            username search mode (no Plex login)
#   ./setup.sh plexauth   Plex Auth mode against the mock plex.tv
#
# Writes .env (project name, ports, auth mode) and creates data/.
set -eu
cd "$(dirname "$0")"

MODE="${1:-}"
case "$MODE" in
	""|search) PLEX_AUTH=false ;;
	plexauth) PLEX_AUTH=true ;;
	*) echo "usage: $0 [search|plexauth]" >&2; exit 2 ;;
esac

WORKTREE=$(basename "$(git rev-parse --show-toplevel 2>/dev/null || dirname "$(pwd)")" | tr -c 'a-zA-Z0-9\n' '-' | tr 'A-Z' 'a-z')
PROJECT="wr-$WORKTREE"

# Each checkout gets its own compose project and port slot, so several can run
# side by side. A slot is taken when another git worktree recorded it, or when
# one of its ports is published by another compose project or otherwise in
# use (separate clones are not git worktrees of each other).
used=""
if git rev-parse --git-dir >/dev/null 2>&1; then
	for wt in $(git worktree list --porcelain | sed -n 's/^worktree //p'); do
		[ "$wt" = "$(git rev-parse --show-toplevel)" ] && continue
		s=$(sed -n 's/^WR_SLOT=//p' "$wt/docker-test/.env" 2>/dev/null || true)
		[ -n "$s" ] && used="$used $s"
	done
fi
foreign_ports=$(docker ps --format '{{.Label "com.docker.compose.project"}} {{.Ports}}' 2>/dev/null | awk -v p="$PROJECT" '$1 != p' || true)
own_running=$(docker ps -q --filter "label=com.docker.compose.project=$PROJECT" 2>/dev/null || true)

slot_ports() {
	b=$((18280 + 10 * $1))
	echo "$((b + 1)) $((b + 2)) $((b + 3))"
}

slot_taken() {
	echo " $used " | grep -q " $1 " && return 0
	for port in $(slot_ports "$1"); do
		echo "$foreign_ports" | grep -q ":$port->" && return 0
		# Our own running containers listen on our ports, so only ask ss when
		# this project is down.
		if [ -z "$own_running" ] && command -v ss >/dev/null 2>&1 &&
			ss -ltn "sport = :$port" 2>/dev/null | grep -q LISTEN; then
			return 0
		fi
	done
	return 1
}

SLOT=""
[ -f .env ] && SLOT=$(sed -n 's/^WR_SLOT=//p' .env)
SLOT=${SLOT:-0}
start=$SLOT
while slot_taken "$SLOT"; do
	SLOT=$((SLOT + 1))
	if [ "$SLOT" -gt 50 ]; then
		echo "No free port slot found." >&2
		exit 1
	fi
done
[ "$SLOT" != "$start" ] && [ -f .env ] && echo "Slot $start is in use elsewhere, moving to slot $SLOT." >&2

# Ports sit away from Wrapperr's default 8282 so a dev instance started with
# `go run .` can keep running next to the harness.
set -- $(slot_ports "$SLOT")
MOCKT_PORT=$1; WR_PORT=$2; MOCKP_PORT=$3

# Host name the browser on this machine uses. With a remote Docker daemon
# (DOCKER_HOST=tcp://host:port) the published ports live on that host.
PUBLIC_HOST=localhost
case "${DOCKER_HOST:-}" in
	tcp://*) PUBLIC_HOST=$(echo "$DOCKER_HOST" | sed -e 's|^tcp://||' -e 's|:.*$||') ;;
esac

# Rootless Docker maps container root to the invoking user, so run as root inside.
PUID=$(id -u); PGID=$(id -g)
if docker info --format '{{.SecurityOptions}}' 2>/dev/null | grep -q rootless; then
	PUID=0; PGID=0
fi

if [ "$PLEX_AUTH" = "true" ]; then
	PLEX_API_URL="http://mock-plex:8080"
	PLEX_PUBLIC_URL="http://$PUBLIC_HOST:$MOCKP_PORT"
else
	PLEX_API_URL=""; PLEX_PUBLIC_URL=""
fi

cat > .env <<ENV
# Written by setup.sh. Re-run ./setup.sh [search|plexauth] to change mode.
COMPOSE_PROJECT_NAME=$PROJECT
WR_SLOT=$SLOT
WR_PORT=$WR_PORT
MOCKT_PORT=$MOCKT_PORT
MOCKP_PORT=$MOCKP_PORT
WR_PUBLIC_URL=http://$PUBLIC_HOST:$WR_PORT
WR_PUID=$PUID
WR_PGID=$PGID
WR_PLEX_AUTH=$PLEX_AUTH
WR_PLEX_API_URL=$PLEX_API_URL
WR_PLEX_PUBLIC_URL=$PLEX_PUBLIC_URL
ENV

mkdir -p data/wrapperr/config data/screenshots

echo "docker-test ready (slot $SLOT, plex auth: $PLEX_AUTH)"
echo "  Wrapperr:      http://$PUBLIC_HOST:$WR_PORT"
echo "  Mock Tautulli: http://$PUBLIC_HOST:$MOCKT_PORT/__mock/info"
echo "  Mock plex.tv:  http://$PUBLIC_HOST:$MOCKP_PORT/__mock/info"
echo
echo "Next: docker compose up -d --build --wait && ./seed.sh"
