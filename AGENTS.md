<!-- BEGIN:nextjs-agent-rules -->
# This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` before writing any code. Heed deprecation notices.
<!-- END:nextjs-agent-rules -->

# TrendMerch Web Agent Instructions

This repo is the frontend for TrendMerch, a Bangladesh-focused social-commerce T-shirt platform.

The immediate product goal is to build the **admin panel first**, not the public storefront.

Before starting admin-panel work, read:

1. `docs/admin-panel-agent-context.md`
2. sibling backend docs:
   - `/home/prosh/projects/trendmerch-api/docs/business-rules.md`
   - `/home/prosh/projects/trendmerch-api/docs/database-schema.md`

## Current Stack

- Next.js `16.2.10`
- React `19.2.4`
- TypeScript
- Tailwind CSS v4
- App Router

## Hard Domain Rules

- Use `users`, not `admin_users`.
- Allowed staff roles are only `admin` and `manager` for now.
- Admin panel comes before storefront.
- Guest checkout is planned later; do not build customer login first.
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

Use typed mock data behind an API-client boundary until backend endpoints are available.

## Verification

Before handing off code changes, run:

```bash
npm run lint
npm run build
```

If either fails, fix it or document the blocker clearly.
