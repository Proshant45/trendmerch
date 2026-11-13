<!-- BEGIN:nextjs-agent-rules -->
# This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` before writing any code. Heed deprecation notices.
<!-- END:nextjs-agent-rules -->

# TrendMerch Web Agent Instructions

This application is the frontend for TrendMerch, a Bangladesh-focused, trend-driven social-commerce merchandise platform. TrendMerch turns cultural moments from social media, memes, film, anime, television, music, gaming, local culture, and creator collaborations into physical merchandise.

The admin panel and public storefront are implemented and consume the Go API. Preserve both when changing shared behavior.

Before starting admin-panel work, read:

1. `docs/admin-panel-agent-context.md`
2. sibling backend docs:
   - `../api/docs/business-rules.md`
   - `../api/docs/database-schema.md`

## Current Stack

- Next.js `16.2.11`
- React `19.2.4`
- TypeScript
- Tailwind CSS v4
- App Router

## Hard Domain Rules

- Use `users`, not `admin_users`.
- Allowed staff roles are only `admin` and `manager` for now.
- Keep admin operations and public storefront authentication separate.
- T-shirts are one merchandise type, not the platform identity. Product, variant, order, drop, custom-request, and storefront models must remain merchandise-type agnostic.
- Keep three axes separate: merchandise type (T-shirt, hoodie, cap, bag, etc.), inspiration/concept (meme, film, anime, local culture, etc.), and fulfilment mode (ready stock, preorder, custom, bulk).
- Use generic product-owned options for purchasable variation. Do not add new fixed `tshirt_type`, `size`, or `color` assumptions to universal contracts.
- Trend-derived concepts require an explicit rights and sensitivity review before publication. Popularity is not proof of permission to sell.
- Ready-stock checkout supports guests; preorder checkout requires customer authentication.
- Payment gateway, courier API, social automation, reviews, loyalty, and online design editor are not MVP admin-panel tasks.

## First Admin Scope

Start with:

- `/admin` shell/layout
- dashboard cards
- products
- variants
- drops/preorders
- orders
- payment verification
- delivery tracking
- custom requests
- bulk requests
- production batches

Use the existing typed HTTP clients in `lib/api`. Keep mocks confined to tests.

## Verification

Before handing off code changes, run:

```bash
npm run lint
npm run build
```

If either fails, fix it or document the blocker clearly.
