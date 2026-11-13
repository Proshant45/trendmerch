# Plan 002: Serve authoritative manual-payment instructions at checkout

> **Executor instructions**: Follow each step and verification gate. Never copy a real credential or payment destination into source, fixtures, logs, or this plan. Preserve unrelated working-tree changes.
>
> **Drift checks**:
> - Frontend: `git diff --stat 7b6f097..HEAD -- app/checkout lib/api features`
> - Backend: `git -C /home/prosh/projects/trendmerch-api diff --stat 866af59..HEAD -- internal db/migrations`

## Status

- **Execution**: DONE (2026-07-16)
- **Priority**: P1
- **Effort**: M
- **Risk**: MED
- **Depends on**: `plans/001-checkout-lifecycle-test-baseline.md`
- **Category**: bug, security
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

Checkout currently presents one hard-coded destination for both bKash and Nagad. A stale or method-incompatible destination can cause customers to transfer money incorrectly. Checkout must render enabled, method-specific instructions from an authoritative backend configuration and block manual payment when none exists.

## Current state

- `app/checkout/page.tsx:657-673` offers both manual methods but embeds one destination identifier directly in the client source.
- `app/admin/(operations)/settings/business/page.tsx` already exposes business settings patterns.
- Backend business rules state that transaction submission is not verification and business/payment configuration is operational data.
- Follow existing authenticated/public API patterns in `lib/api/client.ts` and backend `internal/server/routes.go`.

## Commands

| Purpose | Command | Expected |
|---|---|---|
| Frontend | `npm test && npm run lint && npm run build` | all exit 0 |
| Backend | `go test ./...` | exit 0 |

## Scope

**In scope**:
- Backend payment/business configuration model, service, routes, tests, and migration if no suitable persisted fields exist
- Frontend API contract and checkout payment-instruction UI/tests
- Admin business-settings fields only if required to manage the values

**Out of scope**:
- Payment gateway integration
- Automatic verification
- Storing customer sender credentials as business configuration
- Any hard-coded production destination

## Steps

### Step 1: Confirm or add the authoritative configuration contract

Inspect business-profile/settings schema first. Reuse existing bKash/Nagad issuer fields if they represent customer payment destinations; otherwise add explicit enabled flag, display label, destination, and instructions per supported method. Do not overload document issuer fields if their semantics differ.

Expose a public read model containing only safe display data. Never expose internal credentials or API secrets.

**Verify**: backend unit tests prove disabled methods are omitted and no secret/config-internal fields serialize.

### Step 2: Make checkout depend on the selected method's live instructions

Fetch the safe configuration through the frontend API boundary. Render method-specific destination/instructions. Disable method selection and submission when configuration is missing or disabled. Remove the embedded destination from `app/checkout/page.tsx`.

**Verify**: `rg -n "official wallet number" app/checkout/page.tsx` shows dynamic rendering only; no destination literal remains.

### Step 3: Add admin validation if configuration is editable

Use the existing business settings form/action conventions. Validate normalized Bangladesh wallet numbers and prevent enabling a method without a destination. Do not add new staff roles.

**Verify**: backend and frontend tests cover enabled bKash, enabled Nagad, one disabled method, and no methods configured.

## Test plan

- Public response minimizes fields.
- Each selected method shows its own instruction.
- Missing configuration blocks submission.
- Switching methods updates instructions without retaining the previous destination.

## Done criteria

- [ ] No payment destination is hard-coded in checkout source.
- [ ] Disabled/unconfigured methods cannot be submitted.
- [ ] Tests, lint, build, and backend tests pass.
- [ ] No unrelated files modified.

## STOP conditions

- Existing issuer fields have ambiguous semantics; stop for a domain decision instead of reusing them.
- The change would expose an API credential or private operational secret.
- Supporting configuration requires a new external payment integration.

## Maintenance notes

Keep display instructions separate from future gateway credentials. Reviewers should inspect the public DTO for accidental secret exposure.
