#!/usr/bin/env bash

set -euo pipefail

migration_name="${1:-}"

if [[ -z "$migration_name" ]]; then
	echo "usage: make migration name=lowercase_snake_case" >&2
	exit 2
fi

if [[ ! "$migration_name" =~ ^[a-z][a-z0-9_]*$ ]]; then
	echo "migration name must be lowercase snake_case and start with a letter" >&2
	exit 2
fi

migration_dir="db/migrations"
highest_version=0

for migration_path in "$migration_dir"/[0-9][0-9][0-9][0-9]_*.sql; do
	[[ -e "$migration_path" ]] || continue
	filename="${migration_path##*/}"
	version="${filename%%_*}"
	numeric_version=$((10#$version))
	if (( numeric_version > highest_version )); then
		highest_version=$numeric_version
	fi
done

if (( highest_version == 0 )); then
	echo "no numbered SQL migration found in $migration_dir" >&2
	exit 1
fi

next_version=$((highest_version + 1))
printf -v padded_version '%04d' "$next_version"
migration_path="$migration_dir/${padded_version}_${migration_name}.sql"

if [[ -e "$migration_path" ]]; then
	echo "migration already exists: $migration_path" >&2
	exit 1
fi

cat >"$migration_path" <<'SQL'
-- +goose Up


-- +goose Down

SQL

echo "created $migration_path"
