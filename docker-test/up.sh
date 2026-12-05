#!/bin/sh
# One step from a checkout (or a code change) to a seeded, running harness:
# setup (when needed), rebuild Wrapperr from this checkout, wait for health, seed.
#
#   ./up.sh               keep the current mode (search mode on first run)
#   ./up.sh plexauth      switch to Plex Auth mode
#   ./up.sh search        switch to username search mode
set -eu
cd "$(dirname "$0")"
if [ -n "${1:-}" ] || [ ! -f .env ]; then
	./setup.sh "${1:-search}"
fi
docker compose up -d --build --wait --quiet-pull
./seed.sh
