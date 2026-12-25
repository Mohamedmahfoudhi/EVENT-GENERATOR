#!/bin/sh
# Saves the database and the uploaded files of production in a folder named after the time.
#   BACKUP_DIR   where to write, ./backups by default
#   KEEP_DAYS    older backups are deleted, 14 by default
# APP_SECRET is not in the backup. Without it, tickets already sent cannot be read after a restore.
set -eu
cd "$(dirname "$0")/.."
umask 077
dir=${BACKUP_DIR:-backups}
keep=${KEEP_DAYS:-14}
case "$keep" in ''|*[!0-9]*) echo "KEEP_DAYS must be a number" >&2; exit 1 ;; esac
compose=./scripts/production.sh
name=$(date -u +%Y-%m-%dT%H%M%SZ)
tmp="$dir/.$name"
mkdir -p "$dir"
mkdir "$tmp"
trap 'rm -f "$tmp/database.dump" "$tmp/files.tar" "$tmp/SHA256SUMS"; rmdir "$tmp" 2>/dev/null || true' EXIT

# The database comes first, so every file it mentions is still there to be copied.
$compose exec -T postgres sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$tmp/database.dump"
$compose run --rm -T --no-deps migrate /app/cli files export > "$tmp/files.tar"

# A backup that cannot be read is worse than an error now.
$compose exec -T postgres pg_restore --list < "$tmp/database.dump" > /dev/null
tar -tf "$tmp/files.tar" > /dev/null
if command -v sha256sum > /dev/null; then sum=sha256sum; else sum="shasum -a 256"; fi
(cd "$tmp" && $sum database.dump files.tar > SHA256SUMS)
mv "$tmp" "$dir/$name"
trap - EXIT
echo "Saved $dir/$name"

find "$dir" -mindepth 1 -maxdepth 1 -type d -name '20??-??-??T??????Z' -mtime +"$keep" | while IFS= read -r old; do
  rm -f "$old/database.dump" "$old/files.tar" "$old/SHA256SUMS"
  rmdir "$old" && echo "Deleted $old"
done
