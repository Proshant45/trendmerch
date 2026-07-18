# Plan 002: Enforce stock-aware ready-stock cart quantities

> **Executor instructions**: Work in `/home/prosh/projects/trendmerch-web`. Preserve all unrelated changes. Follow every verification gate and update `/home/prosh/projects/trendmerch-api/plans/README.md` when complete.
>
> **Drift check (run first)**: `git diff --stat 6dccfe9..HEAD -- app/products/[id]/page.tsx components/storefront/cart-context.tsx components/storefront/cart-drawer.tsx tests/checkout-contracts.test.tsx`

## Status

- **Priority**: P1
- **Effort**: S (hours)
- **Risk**: LOW
- **Depends on**: none
- **Category**: bug
- **Planned at**: frontend `6dccfe9`, backend `d816a0f`, 2026-07-17

## Why this matters

Ready-stock product and cart quantity controls can increase without reference to authoritative displayed availability. The backend safely rejects excessive quantities, but customers only discover the problem during quoting or checkout. The frontend should prevent known-invalid quantities while retaining the server as final authority because stock can change concurrently.

## Current state

- `app/products/[id]/page.tsx:364-369` increments quantity without a maximum.
- `components/storefront/cart-drawer.tsx:203-210` increments cart quantities without a maximum.
- `CartItem` in `components/storefront/cart-context.tsx` does not retain available stock.
- `tests/checkout-contracts.test.tsx` already tests cart separation and canonical variant identity; extend this test style.
- Backend `internal/orders/checkout.go:252-265` aggregates requested quantities and rejects amounts above current available stock. Do not weaken or duplicate this authority.

## Scope

**In scope**:

- `app/products/[id]/page.tsx`
- `components/storefront/cart-context.tsx`
- `components/storefront/cart-drawer.tsx`
- `tests/fixtures/checkout.ts`
- `tests/checkout-contracts.test.tsx`

**Out of scope**:

- Backend inventory logic
- Preorder quantity caps unless the backend exposes an authoritative preorder cap
- Cart redesign or stock reservation at add-to-cart time
- Stale-cart recovery beyond safe normalization of the new field

## Steps

### Step 1: Preserve ready-stock availability on cart lines

Add an optional `availableStock` field to `CartItem`. Populate it from the selected ready-stock variant in the product detail flow. Do not treat it as authoritative during checkout; it is a UI constraint based on the latest product response. For preorder lines, leave it undefined.

**Verify**: `npm test -- --run tests/checkout-contracts.test.tsx` passes after fixture updates.

### Step 2: Clamp product and cart controls

On a ready-stock product, disable increment when quantity reaches `selectedVariant.availableStock`, clamp quantity when the selected variant changes, and prevent adding a quantity above availability. In the cart drawer/context, prevent increments above a ready-stock line's `availableStock` and show a concise stock-limit message. Existing local-storage lines without the field must continue to load and remain subject to server quote validation.

Avoid applying ready-stock stock rules to preorder items.

**Verify**: focused component/contract tests cover a stock of 2, reject the third increment, and confirm preorder quantities are unaffected.

### Step 3: Cover duplicate add behavior

When the same variant is added twice, ensure the combined quantity cannot exceed its known availability. Update the stored availability with the newest product response rather than keeping an older, larger value.

**Verify**: add a regression test to `tests/checkout-contracts.test.tsx` that adds quantity 2 twice for stock 3 and asserts the final quantity is at most 3.

### Step 4: Run frontend verification

Run `npm test`, `npm run lint`, and `npm run build`.

## Done criteria

- [ ] Ready-stock quantity controls cannot exceed known available stock.
- [ ] Duplicate adds cannot exceed the current known limit.
- [ ] Preorder behavior is unchanged.
- [ ] Legacy local-storage carts still load.
- [ ] Backend quote/checkout remains final authority.
- [ ] Tests, lint, and build pass.

## STOP conditions

- Stop if the public product response does not contain per-variant available stock.
- Stop if enforcing the cap requires treating cart state as an inventory reservation.
- Stop if unrelated visual or brand files would need modification.

## Maintenance notes

The cart value is advisory and can become stale. Never remove server-side availability checks. If live inventory streaming is later introduced, update `availableStock` through that channel without changing the checkout invariant.

