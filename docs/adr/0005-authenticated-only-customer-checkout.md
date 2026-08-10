# Authenticated-Only Customer Checkout

All customer-facing checkout requires a valid customer JWT obtained through verified email registration, email/password login, or phone+OTP login. Phone remains mandatory operational contact data even when email is the authentication method. We removed the guest checkout endpoint (`POST /v1/checkout/ready-stock` without auth) that previously accepted customer details in the request body.

Administrator-created phone-only customer profiles remain valid and authenticate through phone OTP. Phone OTP never creates an unknown customer. Claiming an existing phone-only profile through a newly supplied email is deliberately outside this decision.

**Why:** Phone-based identity is central to TrendMerch — delivery failure tracking, order history, and customer profiles all key off `phone_normalized`. Guest checkout allowed unverified phone numbers, which weakened the reliability of customer matching. Requiring OTP-verified identity before checkout ensures the customer record is trustworthy and enables self-service order lookup without a separate public lookup endpoint.

**Trade-off:** This adds one extra step (OTP verification) before a customer can complete a purchase. Admin-created orders bypass this requirement — admins can still create orders with find-or-create customer lookup by phone.
