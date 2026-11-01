# Database migrations

`0001_baseline.sql` represents the complete schema after the database reset. The pre-reset migration chain remains available in Git history, but it is not part of the active version sequence.

Create every new migration from the repository root:

```bash
make migration name=add_order_notes
```

With only the baseline present, this creates:

```text
db/migrations/0002_add_order_notes.sql
```

The generator uses the next number after the highest active migration. Names must be lowercase snake_case. Commit both Up and Down behavior, keep migrations reviewable, and verify them against an empty PostgreSQL database before merging.

Apply migrations with Goose:

```bash
goose -dir db/migrations postgres "$DATABASE_URL" up
```

On Heroku, `heroku.yml` runs `/app/bin/migrate` before promoting the release. The script uses `DATABASE_MIGRATION_URL` when set, otherwise `DATABASE_URL`, and defaults its version table to `public.goose_db_version`. See [the hosted deployment runbook](../../docs/deployment.md) for Supabase pooler, search-path and extension requirements. Never run the baseline Down migration on a Supabase project: it drops the entire `public` schema.

Do not restore the retired migration files into this directory. A fresh database applies `0001`, then `0002` and later migrations in order. Once any shared environment has applied the baseline, treat `0001_baseline.sql` as immutable.
