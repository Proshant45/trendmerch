# Plan 006: Revalidate and display the live preorder promise at checkout

> **Executor instructions**: Build on the authoritative quote from plan 005. Do not create a second drop-fetch or pricing path.
>
> **Drift check**: `git diff --stat 7b6f097..HEAD -- app/checkout/page.tsx lib/api/customer.ts components/storefront/cart-context.tsx`

## Status

- **Execution**: DONE (2026-07-16)
- **Priority**: P1
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `plans/005-authoritative-preorder-quote.md`
- **Category**: bug
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

Persisted preorder cart lines omit the campaign close date and production/delivery promise. Checkout therefore cannot show the customer the current promise immediately before ordering, as required by the business rules. The quote response from plan 005 should become the single revalidation and presentation source.

## Current state

- `components/storefront/cart-context.tsx:7-25` stores drop/product/payment identifiers but not lifecycle windows.
- `app/checkout/page.tsx:91-122` never loads current campaign state for preorder carts.
- `app/checkout/page.tsx:585-597` shows generic preorder copy without close or delivery dates.
- Business rules require close date and estimated delivery before checkout.

## Commands

`npm test`, `npm run lint`, and `npm run build` must pass.

## Scope

**In scope**: preorder checkout promise panel, quote refresh/expiry behavior, stale-cart error handling, tests.

**Out of scope**: storing date promises permanently in localStorage, changing backend lifecycle, notifications.

## Steps

### Step 1: Render the server-returned campaign promise

Display drop name/code, live close date/time in Asia/Dhaka, estimated production if available, estimated delivery range, payment rule, and quote expiry beside the final order summary and submit control.

**Verify**: tests assert every required promise field appears for a valid quote.

### Step 2: Handle stale and closed carts explicitly

When the quote reports closed, changed assortment, or invalid terms, disable payment/submission and offer links back to the drop plus item removal. Never silently reinterpret the line as ready stock.

**Verify**: tests cover closed drop, removed variant, changed advance, and expired quote.

## Done criteria

- [ ] Customers see current close and delivery windows before submission.
- [ ] Stale carts remain recoverable but cannot submit.
- [ ] No campaign promise is trusted from localStorage.
- [ ] Tests, lint, and build pass.

## STOP conditions

- Plan 005 quote does not include the required promise fields.
- Product asks to permit checkout after close; stop for a domain-rule change.

## Maintenance notes

Use the existing date formatting conventions and Asia/Dhaka business timezone; do not compare locale-formatted strings.
