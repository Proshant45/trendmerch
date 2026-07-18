# Plan 001: Keep the customer bearer token server-side

> **Executor instructions**: Work in `/home/prosh/projects/trendmerch-web`. Follow every step and verification gate. Preserve unrelated changes, especially the current `next.config.ts` and brand-asset changes. Update the status row in `/home/prosh/projects/trendmerch-api/plans/README.md` when complete.
>
> **Drift check (run first)**: `git diff --stat 6dccfe9..HEAD -- features/auth/actions/customer-session.ts lib/auth/customer-session.ts app/checkout/page.tsx app/account/page.tsx components/storefront/customer-reviews.tsx`
> If these files have materially changed, compare the current behavior described below and stop if the intended boundary no longer applies.

## Status

- **Priority**: P0
- **Effort**: M (about one day including tests)
- **Risk**: MED — authentication and all customer commerce calls move boundaries
- **Depends on**: none
- **Category**: security
- **Planned at**: frontend `6dccfe9`, backend `d816a0f`, 2026-07-17

## Why this matters

The customer JWT is stored in an `HttpOnly` cookie, but `checkCustomerAuth()` returns it through a server action to client components. That makes the bearer credential readable by browser JavaScript and weakens the intended XSS protection. Customer-facing API calls must execute on the server, reading the cookie there; client components should receive customer data and operation results, never the token.

## Current state

- `lib/auth/customer-session.ts:25-34` correctly writes `trendmerch_customer_token` with `httpOnly`, `sameSite: "lax"`, and production `secure`.
- `features/auth/actions/customer-session.ts:95-105` returns `{ authenticated: true, token, user }`.
- `app/checkout/page.tsx:72-75` stores that token in React state and passes it to quote, checkout, profile, and payment-attempt API functions.
- `app/account/page.tsx:109-122` and `components/storefront/customer-reviews.tsx:202-204` repeat the exposure.
- Existing API types and low-level calls live in `lib/api/customer.ts`; keep them reusable on the server.
- Follow the existing server-action pattern in `features/auth/actions/customer-session.ts`, including Zod validation where input is user-controlled.

## Commands

| Purpose | Command | Expected result |
|---|---|---|
| Focused tests | `npm test -- --run tests/checkout-contracts.test.tsx` | exit 0 |
| Full tests | `npm test` | all tests pass |
| Lint | `npm run lint` | exit 0 |
| Build | `npm run build` | exit 0 |

## Scope

**In scope**:

- `features/auth/actions/customer-session.ts`
- New customer server-action modules under `features/customer/actions/` or feature-specific `actions/` directories
- `app/checkout/page.tsx`
- `app/account/page.tsx`
- `components/storefront/customer-reviews.tsx`
- Tests under `tests/` for the new boundary
- Minimal type-only changes in `lib/api/customer.ts`

**Out of scope**:

- Backend authentication or JWT format
- Admin authentication
- Cookie lifetime changes
- Guest checkout
- Visual redesign
- Unrelated frontend working-tree changes

## Steps

### Step 1: Add authenticated customer server actions

Create server actions for every customer API operation currently invoked by the three client components. Each action must call `requireCustomerToken()` or `getCustomerToken()` internally and then call the existing typed API function with the token. Validate mutation inputs at the server-action boundary. Return serializable domain results or a stable error result; never return the token.

At minimum cover authentication/profile, ready-stock and preorder quotes/checkouts, payment-attempt submission, account-order loading, and review submission/loading where authentication is required.

**Verify**: `rg -n "return.*token|token," features/auth/actions features/customer/actions` must not find a server action returning the customer token.

### Step 2: Remove token state and direct authenticated API calls from clients

Change checkout, account, and customer reviews to call the new authenticated server actions. Replace `token` state with an authenticated/user state where necessary. `checkCustomerAuth()` must return only `{ authenticated, user }`. Preserve loading, redirect, retry, idempotency-key, and toast behavior.

**Verify**: `rg -n "auth\.token|setToken\(|token!" app/checkout/page.tsx app/account/page.tsx components/storefront/customer-reviews.tsx` returns no matches.

### Step 3: Add credential-boundary regression tests

Test that `checkCustomerAuth()` has no token property and that checkout-facing client code can quote and submit through the server action without accepting a token parameter. Mock the cookie/token reader and low-level API module at the server-action boundary; assert the token is passed only from server code to the low-level API call.

**Verify**: `npm test -- --run tests/checkout-contracts.test.tsx` passes with the new assertions.

### Step 4: Run the complete frontend gate

Run `npm test`, `npm run lint`, and `npm run build`.

## Done criteria

- [ ] No customer server action returns the bearer token.
- [ ] Checkout, account, and review client components contain no customer token state.
- [ ] Authenticated commerce calls still send the server-read token to the backend.
- [ ] Idempotency keys remain stable across retries.
- [ ] Full test, lint, and build commands pass.
- [ ] No unrelated working-tree files are modified.

## STOP conditions

- Stop if Next.js server actions cannot preserve the existing idempotent retry behavior without a public contract change.
- Stop if any required authenticated call must run directly from the browser for a documented reason.
- Stop if the work requires modifying backend JWT behavior or the unrelated frontend changes.

## Maintenance notes

New authenticated customer operations must use the same server-side boundary. Reviewers should reject future code that serializes the customer token into client props, action results, local storage, or React state.

