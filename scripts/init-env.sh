#!/bin/sh
# Creates .env from .env.example with random secrets. In an existing .env, only the variables that are
# missing are added: no value is ever changed.
set -eu
cd "$(dirname "$0")/.."
umask 077
fill() {
  case "$1" in
    [A-Z]*=CHANGE_ME) printf '%s=%s\n' "${1%%=*}" "$(openssl rand -hex 24)" ;;
    *) printf '%s\n' "$1" ;;
  esac
}
if [ ! -e .env ]; then
  while IFS= read -r line || [ -n "$line" ]; do fill "$line"; done < .env.example > .env
  echo "Created .env with random secrets."
  exit 0
fi
added=""
while IFS= read -r line || [ -n "$line" ]; do
  case "$line" in [A-Z]*=*) ;; *) continue ;; esac
  name=${line%%=*}
  if ! grep -q "^$name=" .env; then
    [ -n "$added" ] || [ -z "$(tail -c 1 .env)" ] || echo >> .env
    fill "$line" >> .env
    added="$added $name"
  fi
done < .env.example
if [ -n "$added" ]; then echo "Added to .env:$added"; else echo ".env is complete, nothing changed."; fi
