# Database migrations

`0001_baseline.sql` represents the complete schema after the database reset. Migration numbers `0002` through `0066` belonged to the retired pre-reset chain and must not be reused.

Create every new migration from the repository root:

```bash
make migration name=add_order_notes
```

With only the baseline present, this creates:

```text
db/migrations/0067_add_order_notes.sql
```

The generator uses the next number after the highest migration at or above `0067`. Names must be lowercase snake_case. Commit both Up and Down behavior, keep migrations reviewable, and verify them against an empty PostgreSQL database before merging.

Apply migrations with Goose:

```bash
goose -dir db/migrations postgres "$DATABASE_URL" up
```

Do not restore or renumber the retired migration files. A fresh database must apply `0001`, then `0067` and later migrations in order.
