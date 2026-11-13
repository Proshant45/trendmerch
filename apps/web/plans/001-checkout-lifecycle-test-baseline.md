# Plan 001: Establish checkout and lifecycle regression coverage

> **Executor instructions**: Follow each step and verification gate. Do not implement any audited bug fix in this plan. Preserve all pre-existing working-tree changes. Update this plan's row in `plans/README.md` when done.
>
> **Drift checks (run first)**:
> - Frontend: `git diff --stat 7b6f097..HEAD -- package.json app/checkout components/storefront app/products app/account lib features`
> - Backend: `git -C /home/prosh/projects/trendmerch-api diff --stat 866af59..HEAD -- internal/orders internal/drops`
>
> If current code differs materially from the state described below, STOP and report.

## Status

- **Execution**: DONE (2026-07-16)
- **Priority**: P1
- **Effort**: M
- **Risk**: LOW
- **Depends on**: none
- **Category**: tests
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

Checkout money calculations, stale-cart behavior, preorder eligibility, idempotency, and order lifecycle races currently lack an end-to-end regression baseline. The frontend has no test command, while important backend concurrency tests are sequential. This plan creates the harnesses required by plans 002–009 without changing production behavior.

## Current state

- `package.json:5-9` has `dev`, `build`, `start`, and `lint`, but no test script or test dependency.
- `app/checkout/page.tsx` concentrates both checkout modes and payment-attempt orchestration in one client component.
- `internal/orders/repository_integration_test.go` demonstrates the existing real-Postgres integration pattern.
- `Makefile:42-44` runs integration tests using `RUN_INTEGRATION=1`.
- Domain invariant: ready-stock and preorder create separate orders; money is integer poisha; preorder terms come from one live drop.

## Commands you will need

| Purpose | Command | Expected |
|---|---|---|
| Frontend lint | `npm run lint` | exit 0 |
| Frontend build | `npm run build` | exit 0 |
| Frontend tests | `npm test` | all tests pass |
| Backend unit tests | `go test ./internal/orders ./internal/drops` from API repo | exit 0 |
| Backend integration | `make itest` from API repo | exit 0 with Docker available |

## Scope

**In scope**:
- `package.json`, lockfile, test-runner configuration
- New frontend tests/helpers under `tests/`, `app/checkout/`, `components/storefront/`, or `lib/`
- Backend test files only under `internal/orders/` and `internal/drops/`

**Out of scope**:
- Production source behavior
- Database migrations
- Visual snapshot tests
- Custom, bulk, courier, and admin UI coverage

## Git workflow

- Suggested branch: `advisor/001-checkout-lifecycle-tests`
- Use conventional commits, e.g. `test: cover checkout lifecycle contracts`.
- Do not push or open a PR unless instructed.

## Steps

### Step 1: Add the smallest supported frontend test runner

Add a React/TypeScript-compatible runner and `npm test` script. Prefer Vitest with jsdom and Testing Library unless the installed Next 16 toolchain makes that incompatible. Add only the configuration and shared setup required for deterministic component/module tests.

**Verify**: `npm test` → exit 0 even before domain tests are added.

### Step 2: Add pure contract tests around cart and money boundaries

Extract no production logic in this plan. Test existing exported seams such as `cartKey`, `cartItemVariantLabel`, poisha/taka conversion, and idempotency-key helpers. Add fixtures representing one ready-stock line and one preorder line with drop/product/advance metadata.

Cover: ready/preorder separation, cross-drop rejection policy, variant identity, integer conversion, and stable idempotency fingerprints.

**Verify**: `npm test` → all new tests pass.

### Step 3: Add backend concurrency-test helpers without changing behavior

Following `internal/orders/repository_integration_test.go`, add reusable barrier/channel helpers that run two transactions on separate connections and capture both results. Add characterization tests for simultaneous identical idempotency keys and edit-versus-confirm. Mark tests to run only under the existing integration flag.

The characterization may assert the current buggy result, but name and comment it clearly so plans 007–009 can invert the assertion.

**Verify**: `go test ./internal/orders ./internal/drops` and `make itest` → exit 0.

## Test plan

- Frontend: cart separation, cross-drop policy, money conversion, idempotency-key stability.
- Backend: deterministic concurrent identical retry and edit/confirm characterization.
- Use explicit synchronization, never sleeps, for race tests.

## Done criteria

- [ ] `npm test`, `npm run lint`, and `npm run build` exit 0.
- [ ] Backend package tests and `make itest` exit 0.
- [ ] No production behavior changes.
- [ ] No files outside scope modified by this plan.
- [ ] `plans/README.md` row updated.

## STOP conditions

- Adding a test runner requires changing Next production configuration or downgrading dependencies.
- Docker/Postgres integration tests cannot run after two attempts.
- A deterministic race test cannot be expressed without production instrumentation.
- Existing user changes overlap a proposed test/config edit and cannot be preserved.

## Maintenance notes

Plans 002–009 should extend these fixtures and invert characterization assertions rather than creating new test frameworks.
