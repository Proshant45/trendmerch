# Transactional idempotency contract

State-changing commands scope an idempotency key to a command family. Within a
database transaction, the command acquires the PostgreSQL advisory transaction
lock for `scope:key` before reading its existing idempotency record.

- The first command validates and commits its aggregate change and replay record atomically.
- An identical concurrent command waits, then reconstructs the committed response.
- Reusing the key with a different operation, aggregate, or request fingerprint returns the family's idempotency-conflict error.
- A failed transaction rolls back both business changes and replay records and automatically releases its lock, so the key can be retried.
- Existing operation names, fingerprints, and persisted records remain unchanged.

The shared scopes are `checkout`, `order-lifecycle`, `drop-lifecycle`,
`order-payment`, `payment-attempt`, `return`, and `inventory`. All commands that
write to the same replay table must use the same scope.
