# Plan 005: Quote preorder totals and amount due before payment

> **Executor instructions**: Treat all client money as display-only. The backend must derive every commercial value. Preserve unrelated changes.
>
> **Drift checks**:
> - `git diff --stat 7b6f097..HEAD -- app/checkout/page.tsx lib/api/customer.ts components/storefront/cart-context.tsx`
> - `git -C /home/prosh/projects/trendmerch-api diff --stat 866af59..HEAD -- internal/orders internal/drops internal/server/routes.go`

## Status

- **Execution**: DONE (2026-07-16)
- **Priority**: P1
- **Effort**: M
- **Risk**: MED
- **Depends on**: `plans/001-checkout-lifecycle-test-baseline.md`, `plans/004-preserve-fulfilment-context-on-product-details.md`
- **Category**: bug
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

Preorder checkout currently shows payment instructions using local cart prices, hard-coded shipping, and unvalidated coupon state. The server resolves authoritative terms only while creating the order, after the customer may already have transferred money. A quote endpoint must return the exact payable snapshot before manual-payment instructions become actionable.

## Current state

- `app/checkout/page.tsx:124-162` uses a ready-stock quote when available but client arithmetic for preorder.
- `app/checkout/page.tsx:183-190` accepts preorder coupon input without quoting it.
- `internal/orders/service.go:330-418` creates preorder orders and derives prices/advances from drop terms.
- Domain rule: money is integer poisha; discounts do not reduce required advance unless their terms explicitly say so.

## Commands

- `npm test && npm run lint && npm run build`
- `go test ./internal/orders ./internal/drops ./internal/server`

## Scope

**In scope**: preorder quote request/response, authenticated route, shared backend resolution logic, frontend API and checkout rendering/tests.

**Out of scope**: creating orders from quotes, reserving preorder capacity, payment gateway integration, mixed carts.

## Steps

### Step 1: Extract one preorder resolution path

Refactor the existing server-side preorder item/term/payment/coupon/delivery calculation into a function usable by both quote and create. It must validate one drop, live/window eligibility, committed variants, quantities, payment rule, delivery zone, coupon scope, rounding, and customer eligibility.

Return item snapshots, subtotal, delivery charge, discounts, rounding adjustment, total, required advance, amount due now, payment rule, close time, and delivery window. Add a short expiry timestamp for UX refresh; do not treat the quote as a reservation.

**Verify**: backend tests prove quote and create produce identical commercial snapshots for the same request.

### Step 2: Add the authenticated quote endpoint

Follow `/checkout/ready-stock/quote` route/auth conventions. Reject mixed drops, closed windows, invalid variants, and ineligible coupons with existing domain errors.

**Verify**: handler tests cover success and each rejection family.

### Step 3: Require a current quote before showing payment instructions

Add `quotePreorder` to `lib/api/customer.ts`. Debounce on cart, zone, and coupon changes. Render all totals and “pay now” from the quote. Disable payment instructions and submit while loading, stale, or failed. On quote failure, preserve the cart and show a recoverable message.

**Verify**: frontend tests cover price/advance changes, coupon rejection, close during checkout, and quote refresh after zone change.

## Done criteria

- [ ] No preorder total or amount-due calculation depends on cart snapshots.
- [ ] Quote and create share calculation logic and match in tests.
- [ ] Payment instructions are unavailable without a valid quote.
- [ ] All commands pass.

## STOP conditions

- Quote/create parity would require duplicating pricing logic.
- Coupon terms do not define whether required advance changes; stop for a domain decision.
- The implementation attempts to reserve stock/capacity during quote.

## Maintenance notes

Quotes are advisory snapshots; plan 007 supplies the atomic final eligibility check at creation.
