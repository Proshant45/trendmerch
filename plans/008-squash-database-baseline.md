# Plan 008: Squash the reset database into one verified baseline

## Status

- **Priority**: P1
- **Effort**: M
- **Risk**: MEDIUM
- **Depends on**: plans 005–007 complete and confirmation that retained databases no longer require historical migrations
- **Category**: database cleanup
- **Execution**: DONE — 2026-07-18

## Outcome

The 66-file pre-reset migration chain was replayed into an empty PostgreSQL 16 database and replaced by `db/migrations/0001_baseline.sql`. Historical data conversions and compatibility columns no longer enter fresh databases.

The baseline preserves the current schema, the `btree_gist` extension, the main inventory location, and the six built-in homepage sections. Its Down migration removes the baseline-owned `public` schema and recreates an empty one.

## Verification

- Replayed all 66 retired Up migrations with `ON_ERROR_STOP=1`.
- Applied the baseline to a second empty database with `ON_ERROR_STOP=1`.
- Compared normalized `pg_dump --schema-only` output from both databases with no differences.
- Verified the main inventory location and six built-in homepage sections.
- Applied the baseline Down migration and verified zero public tables remained.
- Ran `go test ./...` successfully.
- Ran `make itest` successfully against Testcontainers PostgreSQL.

## Maintenance note

Future schema changes start after the retired chain (at migration 0067 or later) so existing Goose histories and fresh baseline databases converge on the same next version.
