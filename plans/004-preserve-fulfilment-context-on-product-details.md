# Plan 004: Resolve product details from an explicit fulfilment offer

> **Executor instructions**: Do not infer preorder or ready-stock mode from inventory or URL shape. Preserve unrelated storefront work.
>
> **Drift checks**:
> - Frontend: `git diff --stat 7b6f097..HEAD -- app/products/[id]/page.tsx lib/api/public-catalog.ts lib/api/public-drops.ts components/storefront/product-card.tsx`
> - Backend: `git -C /home/prosh/projects/trendmerch-api diff --stat 866af59..HEAD -- internal/catalog`

## Status

- **Execution**: DONE (2026-07-16)
- **Priority**: P1
- **Effort**: M
- **Risk**: MED
- **Depends on**: `plans/001-checkout-lifecycle-test-baseline.md`, `plans/003-enforce-drop-detail-purchasability.md`
- **Category**: bug, tech-debt
- **Planned at**: frontend `7b6f097`, backend `866af59`, 2026-07-16

## Why this matters

A catalog product is not itself a purchasable offer. A context-free direct URL currently adapts every active product as ready stock, including products whose current selling mode is preorder. The detail route must resolve an explicit ready-stock or drop offer before presenting purchase controls.

## Current state

- `lib/api/public-catalog.ts:271-305` states public products are ready stock and hard-codes `type: "ready_stock"`.
- `app/products/[id]/page.tsx:58-74` falls back to that adapter whenever `?drop=` is absent.
- Backend `FindPublicProductBySlug` returns active presentation data without returning `selling_mode`; ready-stock checkout separately enforces sellability.
- Drop URLs use `?drop=<slug>` and carry committed campaign terms.

## Commands

- Frontend: `npm test && npm run lint && npm run build`
- Backend: `go test ./internal/catalog ./internal/orders`

## Scope

**In scope**: public product DTO/read model if needed, frontend product/drop adapters, detail routing, product-card links, tests.

**Out of scope**: supporting simultaneous ready-stock and preorder offers for one product; domain spec says one customer-facing selling mode at a time.

## Steps

### Step 1: Expose enough offer identity to classify the request

Prefer a server-returned `selling_mode`/offer discriminator on public product detail, without weakening ready-stock checkout validation. A product in `unavailable` mode may remain readable but must not become purchasable.

**Verify**: backend tests cover ready_stock, preorder, and unavailable serialization.

### Step 2: Normalize details through explicit adapters

Replace the unconditional ready-stock fallback with three states: ready-stock offer, drop preorder offer, and presentation-only unavailable product. A preorder product without a drop context should direct customers to the current campaign rather than fabricate stock controls.

**Verify**: tests cover direct preorder URL, ready-stock URL, valid drop URL, invalid product/drop pair, and unavailable product.

### Step 3: Keep cart payloads mode-specific

Ready-stock items contain variant identity only; preorder items must contain drop, product, payment rule, and required advance. Add assertions so no UI path creates a preorder cart line without those fields.

**Verify**: `npm test` passes contract tests and backend checkout still rejects unsellable variants.

## Done criteria

- [ ] No adapter globally assumes all public products are ready stock.
- [ ] Direct preorder URLs cannot add ready-stock cart lines.
- [ ] Valid drop URLs preserve campaign terms.
- [ ] All verification commands pass.

## STOP conditions

- Product selling mode is intentionally absent from all public DTOs and the owner rejects exposing it.
- The desired model changes to simultaneous ready-stock and preorder offers; that requires a new offer identifier design.

## Maintenance notes

Reviewers should verify that readability and purchasability remain separate and that backend checkout stays authoritative.
