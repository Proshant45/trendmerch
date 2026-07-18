# Plan 006: Make generic options and inventory ledgers the only variant model

> **Executor instructions**: Work in isolated worktrees for `/home/prosh/projects/trendmerch-api` and `/home/prosh/projects/trendmerch-web`. This is a coordinated public-contract and schema change; proceed in small compile-safe steps, preserve unrelated changes, and run every verification gate. Never use destructive git commands or broad formatting. Update plan 006 in `plans/README.md` when done.
>
> **Drift checks (run first)**:
> - Backend: `git diff --stat 1a766c3..HEAD -- internal/catalog internal/orders internal/drops db/migrations docs/database-schema.md docs/er-diagram.md docs/adr`
> - Frontend: `git diff --stat 13963ad..HEAD -- lib/domain/catalog.ts lib/api/public-catalog.ts tests`
> If the frontend still requires legacy variant fields and cannot be changed in the same release, stop and report rather than silently breaking its contract.

## Status

- **Execution**: DONE — backend `949c9ae`, frontend `9bf9053`; fresh PostgreSQL migration execution was unavailable because Docker socket access was denied
- **Priority**: P1
- **Effort**: L
- **Risk**: MED
- **Depends on**: plan 005 recommended; no direct code dependency
- **Category**: migration / tech-debt
- **Planned at**: backend `1a766c3`, frontend `13963ad`, refreshed 2026-07-18

## Why this matters

Variants currently carry two identity systems and two stock representations. Generic option values plus `combination_key` define current variant identity, while `size`, `color_name`, `color_hex`, and `tshirt_type` remain as legacy columns and JSON fields. Inventory ledgers and `inventory_balances` are authoritative, but `product_variants.stock_quantity` and `reserved_quantity` remain in the schema and model. This duplication makes stale values look authoritative and forces new code and tests to understand obsolete concepts.

## Current state

- `docs/adr/0010-generate-variants-from-product-owned-options.md:19-25` declares generic options and immutable SKU/combination keys authoritative; legacy size/color/type columns remain only for migration compatibility.
- `docs/adr/0007-inventory-ledgers-with-cached-variant-totals.md:30-38,49-53` declares ledger-backed inventory authoritative and explicitly anticipates dropping the duplicate variant counters.
- `internal/catalog/types.go:216-233` persists both generic identity and legacy fields/counters.
- `internal/catalog/types.go:589-607` and `657-669` expose legacy fields in admin/public JSON.
- `internal/catalog/repository.go:686-691` sorts variants by legacy size/color columns.
- `internal/catalog/types.go:800+` already derives recognized option presentations such as size from option values; preserve generic option ordering as the source for display.
- `internal/catalog/repository.go:545+` reads stock from `inventory_balances`, which is the authoritative current path.
- `db/migrations/0004`, `0020`, `0035`, `0038`, `0039`, and `0044` encode legacy identities, counters, backfills, rollback guards, or compatibility defaults.
- Historical order item snapshot fields such as `SizeSnapshot`, `ColorSnapshot`, and `TshirtTypeSnapshot` preserve customer-facing purchase evidence and are explicitly out of scope.

## Commands

| Purpose | Command | Expected result |
|---|---|---|
| Inventory | `rg -n "StockQuantity|ReservedQuantity|TShirtType|ColorName|ColorHex|\.Size\b|stock_quantity|tshirt_type|color_name|color_hex" internal/catalog internal/orders db/migrations` | every match classified before editing; obsolete variant matches removed afterward while inventory-balance and order-snapshot matches remain |
| Catalog tests | `GOCACHE=/tmp/trendmerch-go-build go test ./internal/catalog ./internal/inventory` | exit 0 |
| Commerce tests | `GOCACHE=/tmp/trendmerch-go-build go test ./internal/orders ./internal/drops ./internal/server` | exit 0 |
| Full unit suite | `GOCACHE=/tmp/trendmerch-go-build go test ./...` | all pass with Docker, otherwise only reported Docker-provider failure |
| Integration | `GOCACHE=/tmp/trendmerch-go-build make itest` | exit 0 with PostgreSQL/Docker available |

## Scope

**In scope**:

- `internal/catalog/types.go`, repository/service/handler code, and catalog tests using legacy variant fields
- Cross-module adapters/read models in `internal/orders` and `internal/drops` only where they consume removed live variant fields
- Integration-test fixtures that insert `product_variants`
- Migration definitions/backfills directly responsible for the removed columns, subject to the same all-databases-reset proof as plan 005
- `docs/database-schema.md`, `docs/er-diagram.md`, and ADR status/consequence notes
- `plans/README.md`
- Frontend `lib/domain/catalog.ts`, `lib/api/public-catalog.ts`, and directly related catalog contract tests

**Out of scope**:

- Historical order snapshot columns and document rendering
- `inventory_balances.reserved_quantity`; it is authoritative and must remain
- Inventory movements, reservations, reconciliation, or availability formulas
- Generic product option semantics or the 100-combination cap
- Product redesign, new option presentation features, or unrelated storefront collections
- Local cart persistence compatibility fields (`CartItem.size`/`color`) because they support already-saved browser carts and are not backend wire fields
- Full migration squashing

## Git workflow

- Suggested branch: `advisor/006-canonical-variants`
- Prefer logical commits: contract coordination/tests, application model removal, schema removal/docs.
- Suggested final message: `refactor: remove legacy variant identity and stock fields`.
- Do not commit, push, or open a PR unless instructed.

## Steps

### Step 1: Classify every legacy-field consumer and coordinate the API contract

Build a usage list for each candidate field: `size`, `color_name`, `color_hex`, `tshirt_type`, `stock_quantity`, and variant-level `reserved_quantity`. Separate live variant fields from similarly named authoritative inventory fields and historical order snapshots.

Inspect `/home/prosh/projects/trendmerch-web` for JSON-property consumers. The known live wire consumers are the legacy fields on `lib/domain/catalog.ts` and fallback synthesis in `lib/api/public-catalog.ts`; remove that fallback so ordered `option_values` is the only live presentation source. `available_stock` remains the sellable availability field. Preserve local cart persistence fallbacks for already-saved carts because they do not depend on the new API contract.

**Verify**: a review note or commit description lists every external legacy property consumer and its replacement; no consumer is left implicit.

### Step 2: Change application code to use canonical sources

Remove the legacy fields from `ProductVariant`, `VariantResponse`, `PublicVariantResponse`, mapping helpers, write DTOs, and validation that treats them as identity. Replace legacy ordering with stable generic ordering—prefer explicit option/value sort order, then SKU or combination key as a deterministic tie-breaker. Do not derive inventory from the removed counters; use existing `inventory_balances` queries.

Update cross-module live catalog read models only where required. Preserve order-item snapshots and the logic that snapshots option labels into historical display fields; if snapshots currently depend only on the columns being removed, implement snapshot display from ordered option values before deleting them.

**Verify**: catalog, inventory, order, drop, and server focused tests compile and pass.

### Step 3: Update fixtures and strengthen canonical behavior tests

Rewrite unit and integration fixtures so `product_variants` inserts use SKU/combination keys and option join rows rather than legacy size/color/type fields. Add or preserve tests proving:

- default products have one `combination_key='default'` variant;
- option-driven variants return ordered option values;
- list ordering is deterministic without size/color columns;
- availability comes from `inventory_balances`, never variant counters;
- historical order snapshots remain readable after catalog changes.

**Verify**: all focused test commands exit 0.

### Step 3b: Remove frontend wire compatibility

Remove `size`, `color_name`, `color_hex`, `tshirt_type`, and `stock_quantity` from the frontend live variant API type. Delete the fallback that synthesizes option values from legacy size/color wire fields and simplify option-name resolution to use canonical option metadata. Update catalog contract tests to require ordered `option_values` and `available_stock`. Do not remove cart-local compatibility fields or historical order snapshots.

**Verify**: live catalog code has no legacy wire-field reads; `npm test`, `npm run lint`, and `npm run build` all exit 0.

### Step 4: Remove columns from the fresh schema path

Only after proving all upgrade-bearing databases were reset, revise the migration chain so a fresh `product_variants` table never contains the six legacy columns. Remove now-empty compatibility/backfill behavior from migrations 0038, 0039, and 0044 where appropriate, while preserving product-code, SKU, default-variant, and combination-key invariants in their canonical creation migrations.

Update rollback logic in migration 0035 so it no longer queries removed columns. Prefer a coherent fresh-schema definition; do not leave migrations that reference columns which never exist.

If migration history must remain immutable, STOP and instead design a new forward migration that verifies authoritative inventory/option data before dropping columns.

**Verify**: applying all migrations from an empty database succeeds, and schema inspection shows only canonical variant columns. Run the migration integration suites that enumerate `db/migrations`.

### Step 5: Align documentation and ADR status

Regenerate or edit the schema document and ERD to remove the obsolete columns. Update ADR 0007 and ADR 0010 consequences to state that the planned compatibility cleanup is complete; do not rewrite their historical decision context.

**Verify**: documentation searches show no statement that dual legacy columns still remain, while historical order snapshots remain documented.

## Test plan

- Model new tests on existing catalog option reconciliation tests in `internal/catalog/options_test.go` and PostgreSQL fixtures in order/server integration tests.
- Add a repository test for deterministic generic-option variant ordering.
- Add an availability regression test where authoritative inventory balance is nonzero and no variant counter exists.
- Keep an order-response test proving historical snapshots still render.
- Apply all migrations from zero in an isolated PostgreSQL database at least twice.

## Done criteria

- [ ] Live product variants have one identity model: SKU, combination key, and ordered option values.
- [ ] Live availability has one source: inventory balances/ledger state.
- [ ] Public/admin variant JSON no longer presents obsolete identity or counter fields, with frontend consumers coordinated.
- [ ] Historical order snapshots remain intact.
- [ ] No migration references a column absent from its point in the chain.
- [ ] Fresh migrations and focused tests pass.
- [ ] Integration status is accurately reported.
- [ ] Frontend tests, lint, and production build pass with canonical option values and `available_stock`.
- [ ] Unrelated working-tree changes remain intact.

## STOP conditions

- Any retained database needs an in-place upgrade and has not been proven ready for column removal.
- The frontend or another client cannot migrate in the same release.
- Historical snapshots cannot be populated without a product decision about option-label formatting.
- A proposed change touches `inventory_balances.reserved_quantity` or weakens ledger invariants.
- Migration immutability is required.
- In-scope user changes cannot be preserved cleanly.
- Verification fails twice after reasonable corrections.

## Maintenance notes

Reviewers should reject future live catalog code that reintroduces named apparel axes or variant-level stock counters. Apparel-specific presentation belongs in option metadata; inventory belongs in ledger-backed tables. A later migration-baseline squash should happen only after this plan lands, so obsolete columns never enter the new baseline.
