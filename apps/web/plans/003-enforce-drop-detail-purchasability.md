# Plan 003: Prevent purchasing from closed or inactive drop detail pages

> **Executor instructions**: Follow this plan exactly and preserve existing storefront redesign changes.
>
> **Drift check**: `git diff --stat 7b6f097..HEAD -- app/products/[id]/page.tsx components/storefront/drop-experience.tsx lib/api/public-drops.ts`

## Status

- **Execution**: DONE (2026-07-16)
- **Priority**: P1
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `plans/001-checkout-lifecycle-test-baseline.md`
- **Category**: bug
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

Drop cards correctly become non-purchasable outside the live window, but the linked detail page ignores campaign status and time. Customers can add archived, closed, or expired preorder offers to cart and only discover rejection during checkout.

## Current state

- `components/storefront/drop-experience.tsx:32-33` requires `status === "live"` and an open countdown window.
- `app/products/[id]/page.tsx:136-138` defines every preorder with variants as purchasable, regardless of `drop.status`, `starts_at`, or `closes_at`.
- `app/products/[id]/page.tsx:293-306` can therefore claim “Preorder open” for a closed campaign.

## Commands

`npm test`, `npm run lint`, and `npm run build` must all exit 0.

## Scope

**In scope**: `app/products/[id]/page.tsx`, a shared campaign-window helper if needed, and focused tests.

**Out of scope**: backend lifecycle changes, checkout quote work, visual redesign, scheduled-drop public visibility policy.

## Steps

### Step 1: Define one frontend campaign-purchasability function

Create a pure helper accepting status, starts-at, closes-at, and current time. It returns purchasable plus a user-facing reason. Match the existing rule: only a live campaign inside its window is purchasable. Inject time in tests.

**Verify**: tests cover scheduled, live-before-start, live-open, live-at-close, closed, cancelled, and archived.

### Step 2: Apply the result to detail controls

Use the helper for `canPurchase`, availability copy, option controls, quantity controls, and add-to-cart. Preserve browsing for historical drops while removing actionable purchase affordances.

**Verify**: component tests prove closed/archived details cannot call `addToCart`; live/open details can.

## Done criteria

- [ ] Detail and drop card use equivalent eligibility rules.
- [ ] At exactly `closes_at`, purchasing is disabled.
- [ ] Tests, lint, and build pass.
- [ ] No backend or unrelated design files modified.

## STOP conditions

- The backend exposes a different definition of an open window than `status=live && starts_at<=now<closes_at`.
- Implementing this requires the preorder quote contract from plan 005; report the dependency rather than duplicating it.

## Maintenance notes

Once plan 005 lands, prefer server-returned eligibility over client time as the final authority; retain this helper for immediate UI state only.
