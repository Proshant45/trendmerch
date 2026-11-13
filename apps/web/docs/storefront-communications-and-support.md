# Storefront Communications and Support

This specification records the agreed v1 behavior for storefront announcements, email subscriptions, public business identity, and support handling. It describes coordinated frontend and backend work; it is not evidence that the features are implemented.

## Storefront announcements

- A Storefront Announcement is a first-class ordered record, not a settings field.
- Records contain a message, enabled state, optional start and end times, explicit sort order, and an optional action label and URL. Action label and URL must be provided together.
- Every enabled announcement whose schedule includes the current time is returned publicly. Undated announcements remain eligible indefinitely, and the storefront rotates all eligible records in order.
- Announcements are global in v1; page and audience targeting are deferred.
- Reordering is atomic and must contain every current announcement exactly once.
- Admin management uses `promotions.manage`.

## Email subscriptions

- Stay Notified is email-only in v1. Storefront copy must not promise SMS.
- An Email Subscription exists independently of a Customer Account and is unique by normalized, case-insensitive email address.
- Public signup is idempotent. Repeating an active signup creates no duplicate. A new signup for an unsubscribed address reactivates it with fresh consent evidence.
- Current subscription state is stored on the subscription. Subscribe, unsubscribe, and reactivate actions are also recorded as append-only events with timestamp, source, and actor type.
- Public signup responses do not disclose whether an address already exists.
- Public self-service unsubscribe uses an opaque unguessable token; raw email addresses do not appear in unsubscribe URLs.
- Admins can list, search, filter, unsubscribe, and export. Routine deletion is unavailable. Campaign composition and delivery are deferred.
- Admin reactivation requires a documented consent source and timestamp. Staff cannot silently override an unsubscribe.
- Subscriber management and export require `subscribers.manage`. CSV exports are audited with actor, time, filters, and row count, but without copied email contents in the audit payload.

## Business profile and social links

- The singleton Business Profile is the source of official identity and contact data for financial documents and public storefront surfaces.
- Add an optional Trade Licence Number distinct from the existing tax identifier. Accept trimmed text with a reasonable length limit rather than enforcing a jurisdiction-specific format.
- Business Social Links are ordered Business Profile-owned records with a controlled platform, URL, enabled state, and sort order. V1 supports one official link per platform, initially Facebook, Instagram, TikTok, YouTube, and WhatsApp.
- Social-link reordering is atomic and contains every current link exactly once. Only enabled links are public.
- A safe public representation exposes trading name, Business Address, phone, email, logo, Trade Licence Number, and enabled social links. It must not serialize the admin model wholesale.
- `GET /v1/storefront/configuration` composes the safe public Business Profile, enabled social links, and currently eligible announcements for shared navbar/footer use.
- Footer and contact surfaces use this public response. Missing or unavailable values are omitted rather than replaced with fabricated contact data. The bundled brand logo may remain as a visual fallback.
- The Business Address is an official address and does not imply visits, retail access, or order pickup.
- Business Profile, Trade Licence Number, and Business Social Link administration remain admin-role-only.
- Operational hours are removed from the contact page until a day-aware schedule and closure model is designed.

## Support requests

- A Support Request covers general, account, order, payment, delivery, or return help. Custom and Bulk Requests retain dedicated intake flows. A Social Lead remains a distinct inbound social expression of interest.
- Guests may submit with name, Bangladesh phone number, email, controlled subject, and message. Authenticated submissions link to the Customer automatically.
- Categories are `general`, `account`, `order`, `payment`, `delivery`, and `return`.
- Order-related submissions retain the claimed order number separately from a nullable verified Order relationship. Auto-linking occurs only when the authenticated Customer owns the Order; staff verify guest claims.
- Each request receives a human-readable yearly reference such as `TM-SUP-2026-000001`. A reference is not an authentication secret.
- Lifecycle: `open -> in_progress -> waiting_for_customer -> resolved -> closed`. Staff may reopen resolved or closed requests to `open`.
- Invalid requests use terminal `rejected` status with required disposition `spam`, `duplicate`, `out_of_scope`, or `abusive`.
- New requests start at `normal` priority. Staff may set `low`, `normal`, `high`, or `urgent`; customers cannot choose priority.
- A request has an optional assignee and `next_follow_up_at`. Assignment targets an active staff user with `support.manage`.
- V1 provides operational case management: queue, assignment, priority, status, append-only internal notes, and append-only Support Contact Events for manual phone/email attempts or completed interactions. It does not pretend these records are automatically delivered customer replies.
- Authenticated customers may list requests linked to their Customer Account and see only submitted details and current status. Guest lookup is deferred. Customer APIs never expose assignee, priority, internal notes, rejection disposition, or contact logs.
- Normal admin operations never delete Support Requests. Resolution, closure, or rejection retains history.
- Support management requires `support.manage`.
- File attachments, built-in customer conversations, formal SLA calculations, and outbound messaging integrations are deferred.

## Public-write protection

- Subscription and support endpoints enforce strict body limits and rate limits by IP and normalized email or phone where applicable.
- Responses avoid disclosing the existence of emails, Customers, or Orders.
- CAPTCHA is deferred until measured abuse justifies it.

## Admin information architecture

- Announcements appear under Storefront.
- Email Subscriptions appear under Marketing.
- Business identity and social links remain under Business Profile.
- Support Requests are a top-level Operations module.

