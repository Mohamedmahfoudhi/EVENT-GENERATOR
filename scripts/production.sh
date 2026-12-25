#!/bin/sh
# Runs Docker Compose with the production files: ./scripts/production.sh up -d --build
# Do not call it from make, which exports the development variables of .env, and those would win.
#   ENV_FILE     another file than .env.production
#   EXTRA_FILE   one more Compose file, for what is specific to a server
set -eu
cd "$(dirname "$0")/.."
file=${ENV_FILE:-.env.production}
[ -f "$file" ] || { echo "$file does not exist. Create it with ./scripts/init-env.sh .env.production" >&2; exit 1; }
if [ -n "${EXTRA_FILE:-}" ]; then
  exec docker compose --env-file "$file" -f docker-compose.yml -f compose.production.yml -f "$EXTRA_FILE" "$@"
fi
exec docker compose --env-file "$file" -f docker-compose.yml -f compose.production.yml "$@"
