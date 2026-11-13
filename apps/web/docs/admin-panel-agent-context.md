# Admin Panel Agent Context

> Historical initial build brief. The admin panel, storefront, customer authentication,
> guest ready-stock checkout, and courier integration now exist. Use current code
> and `../AGENTS.md` for implementation scope; the deferred-work statements below
> describe the initial build, not restrictions on maintaining existing features.

This document gives coding agents the project context needed to start the TrendMerch admin panel in `trendmerch-web`.

## 1. Project Goal

TrendMerch is a Bangladesh-focused, trend-driven social-commerce merchandise business. It turns approved cultural concepts into multiple physical product types, including T-shirts, hoodies, caps, bags, accessories, and future customizable goods.

The product model is not normal inventory-first ecommerce. It supports:

- ready-stock merchandise
- preorder drops
- custom order requests
- bulk/group order requests
- manual bKash/Nagad payment verification
- COD tracking
- manual courier delivery first
- production batch tracking
- later social/AI automation

The catalog has three independent axes:

- merchandise type: the physical item being made
- concept/inspiration: the trend or approved artwork applied to it
- fulfilment mode: ready stock, preorder, custom, or bulk

Do not model a cap, bag, or hoodie as a T-shirt variant. A concept may be reused across several distinct products, while product-owned options describe purchasable combinations within one physical product.

The first frontend priority is the **admin panel**, not the public storefront.

## 2. Repositories

Frontend repo:

```text
apps/web
```

Backend repo:

```text
apps/api
```

Important backend docs:

```text
apps/api/docs/business-rules.md
apps/api/docs/database-schema.md
```

Agents must read those two backend docs before making admin-panel domain decisions.

## 3. Current Frontend State

The frontend is a fresh Next.js app.

Current stack:

- Next.js `16.2.11`
- React `19.2.4`
- TypeScript
- Tailwind CSS v4
- ESLint
- App Router under `app/`

Current files are still mostly default create-next-app output.

Important rule from `AGENTS.md`:

> This version of Next.js has breaking changes. Before coding Next.js-specific patterns, check local docs in `node_modules/next/dist/docs/` or verify against the installed version.

## 4. Admin Panel Objective

Build an internal operations dashboard for staff users.

The admin panel should help a small team answer:

1. What orders need confirmation?
2. What payments need verification?
3. What drops are live or closing soon?
4. What products/variants are active?
5. What items need production?
6. What orders are ready to ship?
7. What delivery failures need action?
8. What custom/bulk requests need quotes?

Core UX principle:

> Every operational record should show status, assigned staff user where useful, and next action.

## 5. User Roles

Keep auth simple for MVP.

Use table/entity name:

```text
users
```

Do not use `admin_users`.

Allowed roles for now:

```text
admin
manager
```

Do not add roles beyond `admin` and `manager` yet.

## 6. First Admin Modules

The first admin panel should be built in this order:

1. Admin shell/layout
2. Dashboard overview
3. Products
4. Product variants
5. Drops/preorders
6. Orders
7. Payment verification
8. Delivery tracking
9. Custom requests
10. Bulk requests
11. Production batches

Social leads, reply templates, analytics, AI tools, and public storefront can wait.

## 7. Suggested Routes

Use `/admin` as the admin root.

Recommended route structure:

```text
/app/admin/layout.tsx
/app/admin/page.tsx
/app/admin/products/page.tsx
/app/admin/products/new/page.tsx
/app/admin/products/[id]/page.tsx
/app/admin/drops/page.tsx
/app/admin/drops/[id]/page.tsx
/app/admin/orders/page.tsx
/app/admin/orders/[id]/page.tsx
/app/admin/payments/page.tsx
/app/admin/deliveries/page.tsx
/app/admin/custom-requests/page.tsx
/app/admin/bulk-requests/page.tsx
/app/admin/production-batches/page.tsx
```

If Next.js 16 conventions differ, follow the installed version docs.

## 8. Recommended Frontend Structure

Keep code organized by feature.

Suggested folders:

```text
app/
  admin/
components/
  admin/
  ui/
features/
  products/
  drops/
  orders/
  payments/
  deliveries/
  custom-requests/
  bulk-requests/
  production-batches/
lib/
  api/
  format/
  routes/
  types/
```

Do not overbuild global abstractions too early. Start with simple typed API clients and reusable table/form primitives.

## 9. API Assumptions

The backend API is still being built. Admin UI work may start with typed mock data and an API-client boundary.

Recommended API base env var:

```text
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
```

Create a small API client layer so mock data can later be replaced with real HTTP calls without rewriting UI.

Expected future backend resources:

- users
- categories
- size charts
- product designs
- products
- product variants
- drops
- drop products
- customers
- orders
- order items
- payments
- deliveries
- custom requests
- bulk requests
- vendors
- production batches
- production batch items
- status history
- audit logs

## 10. Domain Naming Rules

Use these names consistently:

- `users`, not `admin_users`
- `admin` and `manager` roles only
- `products`
- `product_variants`
- `product_designs`
- `drops`
- `orders`
- `payments`
- `deliveries`
- `custom_requests`
- `bulk_requests`
- `production_batches`

Money fields should be displayed as BDT.

Backend schema uses integer BDT poisha values; display them as taka. Do not use floats for money.

## 11. Core Statuses

### Order status

```text
pending_confirmation
confirmed
processing
production_pending
in_production
ready_to_ship
shipped
delivered
completed
cancelled
returned
refunded
```

### Payment status

```text
unpaid
pending_verification
advance_paid
partially_paid
paid
cod_pending
cod_collected
cod_payout_pending
cod_received
rejected
refunded
```

### Delivery status

```text
not_ready
ready_to_ship
courier_booked
picked_up
in_transit
out_for_delivery
delivered
delivery_failed
return_initiated
returned_to_sender
lost_or_damaged
cancelled
```

### Drop status

```text
draft
scheduled
live
closed
production_pending
in_production
production_complete
archived
cancelled
```

`closing_soon` is a derived UI label based on `closes_at`; it is not persisted as a Drop status.

## 12. Admin Dashboard Cards

First dashboard should show cards for:

- new orders pending confirmation
- payments pending verification
- live drops
- drops closing soon
- orders ready to ship
- failed deliveries
- new custom requests
- new bulk requests
- production batches in progress

Cards can use mock counts until backend endpoints exist.

## 13. Table UX Requirements

Admin list pages should prioritize operational scanning.

Each table should show:

- ID/code
- customer/product/drop name where relevant
- type/category
- status badge
- payment status where relevant
- delivery status where relevant
- created date
- next action
- link to detail page

Filters should come before advanced charts.

Important filters:

- status
- payment status
- delivery status
- order type
- drop
- source platform
- customer phone

## 14. Forms and Validation

Use simple, explicit forms.

Validation rules:

- required fields should be obvious
- money inputs display taka and convert to integer poisha for the API
- phone fields should support Bangladesh numbers and normalize later through backend
- size/color/type fields should use controlled options where possible
- do not allow custom/bulk production actions before quote/advance/proof rules are satisfied

## 15. First Implementation Slice

Recommended first coding slice:

1. Replace default homepage metadata/title with TrendMerch naming.
2. Add `/admin` layout with sidebar/topbar.
3. Add dashboard cards with mock data.
4. Add typed domain constants for statuses and roles.
5. Add product list page with mock product/variant data.
6. Add order list page with mock order/payment/delivery status data.
7. Add payment verification list page with mock pending payments.
8. Add delivery tracking list page with mock delivery records.

Do not implement full auth in the first UI slice unless backend auth endpoints are ready.

## 16. Styling Direction

Keep admin UI clean, dense, and operational.

Recommended style:

- light theme first
- responsive layout
- status badges
- clear tables
- minimal cards
- no flashy ecommerce storefront styling inside admin

Avoid:

- over-animated dashboards
- fake analytics that imply real data
- complex charts before real metrics exist
- hardcoded business decisions that belong in backend

## 17. Verification Commands

Before handing off code changes, run:

```bash
npm run lint
npm run build
```

If either command fails, fix the issue or document the blocker clearly.

## 18. Agent Guardrails

- Read this file before starting admin-panel tasks.
- Read backend `business-rules.md` and `database-schema.md` before changing domain types.
- Do not rename `users` back to `admin_users`.
- Do not add roles beyond `admin` and `manager` without explicit approval.
- Do not implement customer login yet.
- Do not implement public storefront before admin-panel foundation unless asked.
- Do not integrate payment gateway or courier API yet.
- Do not use AI/social automation features in the first admin slice.
- Keep changes small and verifiable.
- Prefer clear domain types and simple UI over clever abstractions.
