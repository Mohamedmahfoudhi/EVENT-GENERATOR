#!/bin/sh
# Puts a backup back in production: ./scripts/restore.sh backups/2027-01-31T020000Z
# The current database is not deleted, it is renamed. Files that are not in the backup stay.
set -eu
[ $# -eq 1 ] || { echo "Usage: $0 FOLDER" >&2; exit 1; }
from=$(cd "$1" && pwd)
cd "$(dirname "$0")/.."
compose=./scripts/production.sh
if command -v sha256sum > /dev/null; then sum=sha256sum; else sum="shasum -a 256"; fi
(cd "$from" && $sum -c SHA256SUMS)

printf 'This stops the application and replaces its data with %s.\nType "restore" to continue: ' "$(basename "$from")"
read -r answer
[ "$answer" = restore ] || { echo "Nothing was changed."; exit 1; }

$compose up -d --wait postgres redis storage
# The backup is restored next to the current database. If that fails, nothing has changed.
$compose exec -T postgres sh -ec 'dropdb -U "$POSTGRES_USER" --if-exists "${POSTGRES_DB}_restore"
  createdb -U "$POSTGRES_USER" "${POSTGRES_DB}_restore"'
$compose exec -T postgres sh -c 'pg_restore -U "$POSTGRES_USER" -d "${POSTGRES_DB}_restore" --no-owner --exit-on-error' < "$from/database.dump"

$compose stop api worker
old=$(date -u +%Y%m%d%H%M%S)
$compose exec -T -e OLD="$old" postgres sh -ec 'psql -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1 -q <<SQL
BEGIN;
ALTER DATABASE "$POSTGRES_DB" RENAME TO "${POSTGRES_DB}_before_$OLD";
ALTER DATABASE "${POSTGRES_DB}_restore" RENAME TO "$POSTGRES_DB";
COMMIT;
SQL'
$compose run --rm -T --no-deps migrate /app/cli files import < "$from/files.tar"
# Also applies the migrations that are newer than the backup.
$compose up -d --wait
echo "Restored. The data from before is in the database <name>_before_$old. Delete it once you have checked the result."
