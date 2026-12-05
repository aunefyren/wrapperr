#!/bin/sh
# Stops the harness and deletes all state in data/ (keeps .env).
set -eu
cd "$(dirname "$0")"
docker compose --profile seed --profile ui down --remove-orphans --volumes
if [ -d data ]; then
	# Containers write data/ as other UIDs; delete it from a container.
	docker run --rm -v "$(pwd)/data:/data" alpine:3.25 sh -c 'rm -rf /data/* /data/.[!.]* 2>/dev/null; true'
	rm -rf data
fi
echo "Clean. Run ./setup.sh to start over."
