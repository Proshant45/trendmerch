# Plan 009: Split Docker-free and PostgreSQL test gates

> **Executor instructions**: Follow this plan step by step. Run every verification command and confirm the expected result before moving to the next step. Touch only the files listed in scope. If a STOP condition occurs, stop and report rather than broadening the change. The reviewer maintains `plans/README.md`; do not edit it.
>
> **Drift check (run first)**: `git diff --stat f96238e..HEAD -- internal/database/database_test.go Makefile README.md .github/workflows/go-test.yml`
> If any in-scope file changed, compare the current behavior below with the live code and stop if the intended test split no longer applies.

## Status

- **Priority**: P0
- **Effort**: S
- **Risk**: LOW
- **Depends on**: none
- **Category**: tests / DX
- **Planned at**: commit `f96238e`, 2026-07-18
- **Execution**: DONE — backend `f28853a`; Docker-free and PostgreSQL integration gates verified locally

## Why this matters

The documented fast test command runs `go test ./...`, but `internal/database.TestMain` unconditionally starts PostgreSQL through Testcontainers. On machines without Docker access, ordinary unit testing fails before the database package runs any assertion. Plan 003 needs an intentional PostgreSQL gate; contributors and CI first need a Docker-free gate whose failures mean code failure rather than missing infrastructure.

## Current state

- `Makefile:41-48` defines `make test` as `go test ./... -v` and `make itest` as `RUN_INTEGRATION=1 go test ./internal/database ./internal/orders ./internal/server -count=1 -v`.
- `internal/orders/repository_integration_test.go:25-28` and `internal/server/inventory_integration_test.go:38-41` skip PostgreSQL cases unless `RUN_INTEGRATION=1`; use this existing convention.
- `internal/database/database_test.go:71-82` starts Testcontainers unconditionally and calls `m.Run()` without propagating its exit code.
- `.github/workflows/go-test.yml:15-18` builds and runs only `go test ./...`; GitHub-hosted runners provide Docker for the Testcontainers-backed integration gate.
- `README.md:96-109` names `make itest` and `make test` but does not explain their infrastructure boundary.

Relevant current shape:

```go
func TestMain(m *testing.M) {
    cfg, teardown, err := mustStartPostgresContainer()
    // ...
    m.Run()
    // ...
}
```

Preserve the repository convention: PostgreSQL tests are explicitly enabled with `RUN_INTEGRATION=1`; ordinary Go tests remain runnable without Docker.

## Commands you will need

| Purpose | Command | Expected on success |
|---|---|---|
| Drift check | `git diff --stat f96238e..HEAD -- internal/database/database_test.go Makefile README.md .github/workflows/go-test.yml` | no output before edits |
| Docker-free gate | `GOCACHE=/tmp/trendmerch-plan009-unit go test ./...` | exit 0 without attempting to connect to Docker |
| Make gate | `GOCACHE=/tmp/trendmerch-plan009-make make test` | exit 0 without Docker |
| Integration gate | `GOCACHE=/tmp/trendmerch-plan009-itest make itest` | exit 0 when Docker is available; otherwise report the infrastructure failure accurately |

## Scope

**In scope**:

- `internal/database/database_test.go`
- `Makefile`
- `README.md`
- `.github/workflows/go-test.yml`

**Out of scope**:

- Application database connection behavior.
- Replacing Testcontainers or PostgreSQL with mocks.
- Changing integration test assertions in `internal/orders` or `internal/server`.
- Plan 003's Playwright harness.
- Dependency upgrades or workflow action-version changes.

## Git workflow

- Work on branch `advisor/009-split-test-gates` in an isolated worktree.
- Make one conventional commit: `test: split unit and postgres gates`.
- Do not push, merge, or open a pull request.

## Steps

### Step 1: Make the database package explicitly integration-only

Update `internal/database/database_test.go` to follow the repository's `RUN_INTEGRATION=1` convention. When the flag is absent, database tests must skip without querying Docker. When present, `TestMain` must start PostgreSQL, run the tests, perform teardown, and propagate the exit code from `m.Run()` with `os.Exit(code)`.

Keep container startup and the existing tests otherwise unchanged. Do not silently skip when `RUN_INTEGRATION=1` is set and Docker startup fails.

**Verify**: `GOCACHE=/tmp/trendmerch-plan009-db go test ./internal/database -v` exits 0, reports the database tests skipped, and contains no Docker permission/provider error.

### Step 2: Clarify the local commands

Keep `make test` as the Docker-free full-package command and `make itest` as the explicit PostgreSQL command. Improve nearby Makefile comments/output and README prose so the boundary is unambiguous: `make test` requires no Docker, while `make itest` requires Docker and runs the PostgreSQL suites with `RUN_INTEGRATION=1`.

Do not add install, container-start, cleanup, or migration side effects to `make test`.

**Verify**: `GOCACHE=/tmp/trendmerch-plan009-make make test` exits 0 without a Docker startup attempt; `rg -n "Docker-free|PostgreSQL|RUN_INTEGRATION" Makefile README.md` shows the documented distinction.

### Step 3: Make CI exercise both gates intentionally

Update `.github/workflows/go-test.yml` so the existing build is followed by a named Docker-free test step and a separate named PostgreSQL integration step using the repository command. Keep the workflow on GitHub-hosted Ubuntu and do not introduce a second database orchestration strategy; Testcontainers owns PostgreSQL lifecycle.

**Verify**: inspect `.github/workflows/go-test.yml` and confirm it runs both `make test` and `make itest` as separate steps. Run `GOCACHE=/tmp/trendmerch-plan009-unit go test ./...` locally and confirm exit 0.

## Test plan

- Without `RUN_INTEGRATION`, run `go test ./internal/database -v` and verify all database tests skip without Docker access.
- Without `RUN_INTEGRATION`, run `go test ./...` and verify every package exits successfully.
- With `RUN_INTEGRATION=1`, the existing database tests must still attempt real PostgreSQL and must fail clearly if Docker is unavailable.
- Review `TestMain` to ensure a nonzero `m.Run()` result is returned through `os.Exit` after teardown.

## Done criteria

- [x] `go test ./...` exits 0 without Docker access or Docker startup attempts.
- [x] Database tests run only when `RUN_INTEGRATION=1` is explicit.
- [x] `TestMain` propagates the test exit code and still tears down its container.
- [x] `make test` and `make itest` document and preserve distinct gates.
- [x] CI runs the Docker-free and PostgreSQL gates separately.
- [x] No application source or tests outside `internal/database/database_test.go` changed.
- [x] Integration execution succeeds, or Docker unavailability is recorded without claiming the integration gate passed.

## STOP conditions

- Stop if GitHub-hosted CI is not allowed to use Docker/Testcontainers.
- Stop if making the unit gate Docker-free requires changing production database code.
- Stop if PostgreSQL tests outside `internal/database` start Docker without honoring the existing integration flag.
- Stop if an in-scope file has materially drifted from the current state above.

## Maintenance notes

New PostgreSQL tests must honor `RUN_INTEGRATION=1` and belong to `make itest`. `make test` should remain the fast universal feedback loop. Plan 003 may build on `make itest`, but its browser/process orchestration remains a separate release gate.
