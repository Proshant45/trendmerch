# Plan 005: Remove legacy drop lifecycle reconciliation

> **Executor instructions**: Work in isolated worktrees for `/home/prosh/projects/trendmerch-api` and `/home/prosh/projects/trendmerch-web`. Preserve all unrelated work, including the production hardening committed as backend `a1dbc81`. Never use reset, checkout, clean, or whole-package formatting. Update plan 005 in `plans/README.md` when done.
>
> **Drift check (run first)**: `git diff --stat d816a0f..HEAD -- internal/drops internal/server/routes.go db/migrations docs/database-schema.md docs/er-diagram.md`
> If the database reset assumption below is not proven, stop before modifying migrations or compatibility behavior.

## Status

- **Execution**: DONE — backend `dce73ec`, frontend `cb50c80`; fresh PostgreSQL migration execution was unavailable because Docker socket access was denied
- **Priority**: P0
- **Effort**: M
- **Risk**: MED
- **Depends on**: plan 004 only for recommended sequencing; no code dependency
- **Category**: migration / tech-debt
- **Planned at**: commit `df1accc`, refreshed 2026-07-18 after plans 004 and the drop-production changes landed

## Why this matters

Migration 0061 marks pre-existing non-draft drops as `legacy_lifecycle=true`, and application code provides a special reconciliation command to snapshot their terms before normal lifecycle processing. A database rebuilt from zero has no pre-0061 drops, so this state is unreachable. Removing it eliminates a database column, a public response field, an admin endpoint, special transaction behavior, production guards, worker predicates, errors, and tests.

## Required assumption

The operator confirmed on 2026-07-18 that every production, staging, development, restored, and externally managed database can start from zero; none must upgrade through migration 0061. This satisfies the destructive migration-history prerequisite. Stop if contrary deployment evidence is discovered during execution.

## Current state

- `db/migrations/0061_harden_drop_lifecycle.sql:12-19` adds `legacy_lifecycle`, translates old statuses, and marks every non-draft existing drop as legacy.
- `internal/drops/types.go:140-169` persists and serializes `Drop.LegacyLifecycle`; the response model also exposes it around line 348.
- `internal/drops/lifecycle.go:207-230` implements `ReconcileLegacy`; `commitDrop` rejects all other lifecycle commands for legacy rows.
- `internal/drops/lifecycle.go:311+` has `LifecycleCommand.ReconcileLegacy` transaction behavior that clears the flag.
- `internal/drops/repository.go:98-101` excludes legacy rows from automatic window processing.
- `internal/drops/production.go:819-820` prevents production work on legacy rows after the committed production hardening in `a1dbc81`.
- `internal/drops/handler.go:160-177` and `internal/server/routes.go:173` expose the admin reconciliation command.
- `internal/drops/errors.go:46` defines `ErrLegacyLifecycle` and handler error mapping includes it.
- `DropStatusFulfilled` in `internal/drops/types.go:22-24` is a separate source-compatibility alias for `production_complete`; remove it in this plan because the reset also removes persisted `fulfilled` rows and the lifecycle spec says `fulfilled` is not a status.

The canonical lifecycle vocabulary is `draft → scheduled → live → closed → production_pending → in_production → production_complete → archived`, with `cancelled` terminal. Preserve that exact model.

## Commands

| Purpose | Command | Expected result |
|---|---|---|
| Inventory | `rg -n "LegacyLifecycle|legacy_lifecycle|ReconcileLegacy|reconcile-legacy|ErrLegacyLifecycle|DropStatusFulfilled|reconcile_legacy" internal db docs --glob '!docs/research/**'` | known compatibility sites before editing; no matches after editing except historical ADR text deliberately retained |
| Focused tests | `GOCACHE=/tmp/trendmerch-go-build go test ./internal/drops ./internal/server` | exit 0 |
| Full unit suite | `GOCACHE=/tmp/trendmerch-go-build go test ./...` | all pass with Docker; otherwise report the known `internal/database` Docker-provider failure |
| Integration | `GOCACHE=/tmp/trendmerch-go-build make itest` | exit 0 with PostgreSQL/Docker available |

## Scope

**In scope**:

- `internal/drops/types.go`
- `internal/drops/lifecycle.go`
- `internal/drops/production.go`
- `internal/drops/repository.go`
- `internal/drops/handler.go`
- `internal/drops/errors.go`
- Drop tests that directly cover compatibility behavior
- `internal/server/routes.go`
- `db/migrations/0061_harden_drop_lifecycle.sql`, but only after the required assumption is proven
- `docs/database-schema.md`
- `docs/er-diagram.md`
- `plans/README.md`

Frontend files in scope after dependency discovery:

- `/home/prosh/projects/trendmerch-web/lib/domain/drops.ts`
- `/home/prosh/projects/trendmerch-web/lib/api/drops.ts`
- `/home/prosh/projects/trendmerch-web/features/drops/actions/drops-actions.ts`
- `/home/prosh/projects/trendmerch-web/features/drops/components/drop-status-manager.tsx`
- `/home/prosh/projects/trendmerch-web/app/admin/(operations)/drops/[id]/page.tsx`

**Out of scope**:

- Rewriting or squashing the complete migration chain
- Changing canonical drop transitions, readiness, finalization, or production behavior
- Deleting historical audit/research documents merely because they mention old behavior
- Existing unrelated storefront-collection or production changes
- Other frontend lifecycle commands, drop status display, reconciliation/finalization UI, and production workspace behavior

## Git workflow

- Suggested branch: `advisor/005-remove-legacy-drops`
- Suggested commit: `refactor: remove legacy drop reconciliation`
- Do not commit, push, or open a PR unless instructed.

## Steps

### Step 1: Establish that the compatibility state is unreachable

Confirm all upgrade-bearing databases have been reset or have no legacy rows. If access to the relevant database is available, query only counts for `legacy_lifecycle=true`; never dump business rows. Record the operator confirmation or count in the PR/commit notes.

**Verify**: explicit operator confirmation covers every environment, or `SELECT count(*) FROM drops WHERE legacy_lifecycle = true` returns zero for every retained database. Otherwise STOP.

### Step 2: Remove the HTTP and service reconciliation surface

Delete the route, handler method/request binding, lifecycle interface method, service implementation, error, and error mapping. Remove `ReconcileLegacy` from `LifecycleCommand` and simplify transaction logic so canonical commands no longer branch on it.

**Verify**: `rg -n "ReconcileLegacy|reconcile-legacy|reconcile_legacy|ErrLegacyLifecycle" internal` returns no matches.

### Step 2b: Remove the frontend compatibility surface

Remove `legacy_lifecycle` from the frontend `Drop` contract, delete `reconcileLegacyDrop`, remove its action import/branch and the `reconcile_legacy` operation union member, delete the `legacyLifecycle` prop and conditional command from `DropStatusManager`, and stop passing the field from the drop detail page. Preserve all canonical lifecycle commands and the close-reconciliation/finalization UI.

**Verify**: `rg -n "legacy_lifecycle|reconcile-legacy|reconcileLegacy|ReconcileLegacy|reconcile_legacy" --glob '*.{ts,tsx}'` returns no matches in the frontend.

### Step 3: Remove the legacy state from domain and persistence code

Delete `LegacyLifecycle` from database/domain and response structs and conversion helpers. Remove lifecycle and production guards. Simplify `ListDueWindows` by deleting the `legacy_lifecycle=false` predicate while preserving its status/time filters and stable ordering.

Remove `DropStatusFulfilled`; replace internal alias references with `DropStatusProductionComplete` without changing the persisted string or allowed transition semantics. Update test names and cases to use `production_complete` vocabulary.

**Verify**: `rg -n "LegacyLifecycle|legacy_lifecycle|DropStatusFulfilled" internal` returns no matches, and `GOCACHE=/tmp/trendmerch-go-build go test ./internal/drops` exits 0.

### Step 4: Make migration 0061 describe fresh-schema behavior

After the reset assumption is proven, remove the `legacy_lifecycle` column addition, old-status conversion updates, legacy marking update, and corresponding down-migration column removal from migration 0061. Do not otherwise change the tables, indexes, selling-mode behavior, term snapshots, or canonical timestamps introduced there.

If migration immutability is required by deployment tooling despite the reset, STOP and report; the alternative is a new migration that drops the column after confirming zero legacy rows.

**Verify**: apply all migrations from zero using the integration harness; schema inspection shows `drops` has no `legacy_lifecycle` column.

### Step 5: Update generated schema documentation and tests

Remove the column from `docs/database-schema.md` and the ERD. Delete compatibility-specific tests and strengthen canonical tests only where coverage would otherwise be lost: scheduled/live window processing, canonical `in_production → production_complete`, and production guard behavior based on canonical state.

**Verify**: focused tests pass and the inventory command finds no live-code or generated-schema compatibility references.

### Step 6: Verify the frontend

Run `npm test`, `npm run lint`, and `npm run build` in the frontend worktree. Use an existing dependency tree copied into the disposable worktree if `npm ci` is unavailable; do not modify the user's main frontend working tree.

**Verify**: all three commands exit 0.

## Test plan

- Preserve existing lifecycle transition, idempotency, readiness, automatic window, finalization, and production tests.
- Update alias-based cases to assert `production_complete` directly.
- Ensure one repository/integration test proves due scheduled/live drops are selected without a legacy predicate.
- Ensure fresh migrations create the canonical `drops` schema and succeed twice from separate empty databases if the test harness supports it.

## Done criteria

- [ ] The required reset assumption is documented and true.
- [ ] No application symbol, route, response field, or schema column represents legacy drop lifecycle.
- [ ] `fulfilled` is not accepted or emitted as a drop status.
- [ ] Canonical lifecycle behavior is unchanged and tested.
- [ ] The frontend has no legacy flag, API call, action branch, prop, or reconciliation command.
- [ ] Canonical drop reconciliation/finalization and production UI remain.
- [ ] Fresh migration application succeeds.
- [ ] Frontend tests, lint, and build pass.
- [ ] Focused tests pass; integration status is accurately reported.
- [ ] Pre-existing uncommitted drop work is preserved.

## STOP conditions

- Any retained database still needs to upgrade old drops.
- Migration files are immutable in the actual deployment process.
- Additional frontend consumers require replacement semantics rather than deletion.
- Existing uncommitted drop changes conflict and cannot be preserved.
- Removing the alias changes the persisted canonical string.
- Verification fails twice after a reasonable correction.

## Maintenance notes

Do not reintroduce migration provenance as permanent domain state. Future incompatible lifecycle migrations should use bounded operational migrations with an explicit removal condition.
