# Customer authentication

## Account model

Customer checkout remains authenticated-only. A customer has one required Bangladesh delivery-contact phone number; email credentials are optional so an administrator may still create a phone-only customer profile. Email registration verifies the email address but does not verify the operational phone number.

Active customer sessions contain the normalized email (when present), normalized phone, and current `auth_version`. Every protected request reloads the customer and rejects disabled accounts or a stale auth version. Password reset increments the version, invalidating every earlier customer JWT. Admin principal validation is unchanged.

## Public endpoints

All routes are under `/v1/auth/customer`.

- `GET /capabilities` returns `email_password_enabled` and `phone_otp_enabled`. The storefront uses this response to omit phone login when SMS delivery is not configured.
- `POST /register` accepts `name`, `email`, `phone`, and `password` and returns `202` with `challenge_id`, `expires_at`, and `resend_available_at`.
- `POST /register/verify` accepts `challenge_id` and `otp`, atomically creates the customer, and returns a session.
- `POST /register/resend` accepts `challenge_id`, invalidates it, and returns a replacement challenge.
- `POST /login` accepts `email`, `password`, and `remember_me`.
- `POST /request-otp` and `POST /verify-otp` retain their `{phone}` and `{phone, otp}` request shapes. Requests for unknown phones are indistinguishable but cannot create or authenticate a customer.
- When `SMS_OTP_ENABLED=false`, phone OTP capability is false and both phone endpoints return `503`; email registration, login, and recovery remain available.
- `POST /password-reset/request` accepts `email` and always returns the same `202` message regardless of account existence.
- `POST /password-reset/verify` accepts `challenge_id` and `otp`; the opaque reset credential is returned only in a short-lived HttpOnly cookie.
- `POST /password-reset/complete` accepts `password` and consumes the reset cookie once. API clients may alternatively send `reset_token` in the JSON body.

Every successful customer authentication returns `{token, expires_at, customer}` and sets an HttpOnly, SameSite=Lax cookie. Normal sessions are 24 hours and use a browser-session cookie. Email login with `remember_me: true` is 30 days and uses a matching persistent cookie.

## Credential and challenge rules

Emails are trimmed and lowercased. Password bytes are never trimmed and must be 8 through 72 bytes before bcrypt hashing. Credential lookup uses a dummy bcrypt comparison for unknown email addresses and all credential failures return `401 invalid credentials`.

OTP challenges use six digits, a five-minute expiry, three attempts, a sixty-second resend cooldown, and a maximum of three sends per destination per ten minutes. A persistent IP limit also applies. The database stores only HMAC-SHA256 digests produced with `OTP_PEPPER`; codes and reset tokens are single-use and consumed under row locks.

Authentication logs must never include OTPs, passwords, reset tokens, or full email/phone values.
