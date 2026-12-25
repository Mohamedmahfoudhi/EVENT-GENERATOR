#!/bin/sh
# Creates .env from .env.example with random secrets, or another file from its own example:
# ./scripts/init-env.sh .env.production. In an existing file, only the variables that are missing are added:
# no value is ever changed.
set -eu
cd "$(dirname "$0")/.."
umask 077
file=${1:-.env}
fill() {
  case "$1" in
    [A-Z]*=CHANGE_ME) printf '%s=%s\n' "${1%%=*}" "$(openssl rand -hex 24)" ;;
    *) printf '%s\n' "$1" ;;
  esac
}
if [ ! -e "$file" ]; then
  while IFS= read -r line || [ -n "$line" ]; do fill "$line"; done < "$file.example" > "$file"
  echo "Created $file with random secrets."
  exit 0
fi
added=""
while IFS= read -r line || [ -n "$line" ]; do
  case "$line" in [A-Z]*=*) ;; *) continue ;; esac
  name=${line%%=*}
  if ! grep -q "^$name=" "$file"; then
    [ -n "$added" ] || [ -z "$(tail -c 1 "$file")" ] || echo >> "$file"
    fill "$line" >> "$file"
    added="$added $name"
  fi
done < "$file.example"
if [ -n "$added" ]; then echo "Added to $file:$added"; else echo "$file is complete, nothing changed."; fi
