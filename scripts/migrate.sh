#!/bin/sh
set -eu

# Use a separate DDL connection when configured. Keep credentials out of argv.
GOOSE_DBSTRING="${DATABASE_MIGRATION_URL:-${DATABASE_URL:-}}"
if [ -z "$GOOSE_DBSTRING" ]; then
  echo "DATABASE_MIGRATION_URL or DATABASE_URL is required for migrations" >&2
  exit 1
fi

export GOOSE_DBSTRING
export GOOSE_DRIVER=postgres
export GOOSE_MIGRATION_DIR="${GOOSE_MIGRATION_DIR:-/app/db/migrations}"
export GOOSE_TABLE="${GOOSE_TABLE:-public.goose_db_version}"

# Forward-only release task. A non-zero result prevents Heroku promotion.
exec goose up
