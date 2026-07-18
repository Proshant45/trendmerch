# Model storefront communications as domain resources

Storefront announcements, email subscriptions, business social links, and support requests are modeled as separate records rather than fields in a generic settings blob. They have materially different ordering, consent, privacy, authorization, lifecycle, and audit requirements; a shared settings document would hide those invariants and couple unrelated public and operational changes.
