# Authenticated-Only Customer Checkout

All customer-facing checkout requires a valid customer JWT obtained via phone+OTP verification. We removed the guest checkout endpoint (`POST /v1/checkout/ready-stock` without auth) that previously accepted customer details in the request body.

**Why:** Phone-based identity is central to TrendMerch — delivery failure tracking, order history, and customer profiles all key off `phone_normalized`. Guest checkout allowed unverified phone numbers, which weakened the reliability of customer matching. Requiring OTP-verified identity before checkout ensures the customer record is trustworthy and enables self-service order lookup without a separate public lookup endpoint.

**Trade-off:** This adds one extra step (OTP verification) before a customer can complete a purchase. Admin-created orders bypass this requirement — admins can still create orders with find-or-create customer lookup by phone.
