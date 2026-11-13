# Architecture Guidelines

TrendMerch will be built as a domain-driven modular monolith using a flat module pattern: `types.go`, `repository.go`, `service.go`, and `handler.go` per module. The goal is to keep the system simple to run today while preserving clear module boundaries so high-growth workflows can scale without a rewrite.

## 1. Architecture Direction

- Start as one deployable Go application.
- Keep the Go backend in `apps/api` and the Next.js frontend in `apps/web` in one repository. They remain separate deployables connected through explicit HTTP API contracts.
- Organize code by business capability, not technical layer first.
- Keep each domain module responsible for its own types, rules, state transitions, repository interface, service, and HTTP handler.
- Use repositories as module-owned seams. Services depend on repository interfaces, not SQL details.
- Use GORM as the project ORM for PostgreSQL repositories.
- Keep infrastructure replaceable: PostgreSQL, HTTP, background jobs, payment integrations, courier integrations, and external storage must sit behind adapters.
- Scale inside the monolith first with better module boundaries, indexes, queues, caching, and worker processes before extracting services.

## 2. Module Boundaries

Each major business capability should become a module under `internal/<module>`.

Initial modules:

| Module | Owns |
|---|---|
| `catalog` | categories, size charts, product designs, products, variants, product images |
| `drops` | drop campaigns, preorder availability, drop lifecycle, production export rules |
| `orders` | customer orders, order lines, order status transitions, stock reservation decisions |
| `payments` | payment records, manual payment verification, COD collection and payout state |
| `delivery` | courier booking, tracking IDs, delivery status, delivery failure handling |
| `customorders` | custom request intake, quote approval, proof approval, production readiness |
| `bulkorders` | bulk inquiry, quote approval, locked size breakdowns, production readiness |
| `customers` | customer profiles, phone normalization, customer risk flags |
| `admin` | admin users, roles, operational assignment, audit/status history |

Modules may call another module only through that module's service interface or an explicit adapter. Do not reach across modules to mutate another module's tables directly from business code.

## 3. Four-File Module Pattern

Use this shape for each meaningful module:

```text
internal/<module>/
  types.go
  repository.go
  service.go
  handler.go
  errors.go        # optional, but expected for non-trivial modules
```

File roles:

- `types.go`: domain models with GORM tags/hooks where needed, status constants, request DTOs, response DTOs, query structs, conversion helpers, and table names.
- `repository.go`: repository interface plus its GORM/PostgreSQL implementation.
- `service.go`: service interface and implementation. This is where business use cases, validation, orchestration, and state transitions live.
- `handler.go`: Gin handlers. Parse transport input, call the service, and map errors to HTTP responses.
- `errors.go`: sentinel errors and module-level error helpers.

Optional helper files are allowed when they protect clarity:

- `validation.go` for reusable validation helpers
- `audit.go` or `event.go` for module-owned audit/event behavior
- `<feature>_adapter.go` for explicit cross-module adapters
- focused generator files such as `tracking_id.go` or `receipt_number.go`

Do not create nested `domain`, `app`, `postgres`, or `http` folders unless a module becomes large enough that the flat file pattern is genuinely hurting locality. The default is one package per module.

## 4. Dependency Rule

Dependencies must point inward:

```text
handler -> service -> repository
service -> types/rules
repository -> database
cmd/server -> module wiring
```

Forbidden dependencies:

- `types.go` depending on handlers or server wiring.
- `service.go` importing Gin or reading HTTP request details.
- `handler.go` calling repositories directly.
- one module's repository implementation importing another module's repository implementation to bypass service logic.
- generic shared business packages that become a dumping ground for rules.

## 5. Repository Pattern

Repositories are interfaces owned by the module that needs them. Keep the interface and GORM implementation together in `repository.go`

Good repository interfaces are small and behavior-focused:

```go
type OrderRepository interface {
	FindForConfirmation(ctx context.Context, id OrderID) (*Order, error)
	Save(ctx context.Context, order *Order) error
}
```

Avoid table-shaped repositories:

```go
type OrderRepository interface {
	CreateOrder(...)
	UpdateOrderStatus(...)
	UpdatePaymentStatus(...)
	UpdateDeliveryStatus(...)
	GetOrderLines(...)
	DeleteOrderLine(...)
}
```

Rules:

- Define repository interfaces in `internal/<module>/repository.go`.
- Implement the GORM/PostgreSQL repository in the same file unless it grows too large.
- Return domain models or explicit read models, not SQL rows.
- Keep SQL and database constraints in repository methods.
- Keep business validation and status transitions in service methods.
- Pass `context.Context` through every repository method.
- Do not let handlers use `*gorm.DB`, raw SQL builders, or repositories directly.
- If a repository exposes `DB()` or `WithTx(*gorm.DB)` for transaction support, only services and wiring code may use it.

## 6. Transactions

Services own transaction boundaries because they know the full business operation.

Examples:

- confirming a ready-stock order and reserving stock
- verifying a manual payment and moving a preorder toward production eligibility
- marking delivery failed and updating customer risk signals
- locking a bulk size breakdown before production

Guidelines:

- A single service method should start and commit the transaction.
- Type methods and validation helpers should not start transactions.
- HTTP handlers should not start transactions.
- Repositories may expose `WithTx(*gorm.DB)` when a service needs transaction-scoped operations.
- If one business operation updates multiple modules, prefer an orchestration service over hidden cross-module writes.

## 7. Domain Rules

Business rules in [business-rules.md](business-rules.md) are the source of truth until replaced by a more specific product decision.

Important rules must be represented as code, not comments:

- preorder production cannot start before required payment
- custom production cannot start before proof approval
- ready-stock reservation happens after order confirmation or payment/COD confirmation
- transaction ID submission is not payment verification
- order, payment, and delivery statuses remain separate concepts
- customer phone numbers must be normalized to canonical Bangladesh format

Status transitions should be explicit service methods or small type-level helper functions. Avoid setting status strings directly across handlers and repositories.

## 8. API Layer

HTTP handlers should stay thin:

- parse path, query, and body inputs
- call one service method
- map service errors to HTTP responses
- return response DTOs

Handlers should not:

- contain business rules
- build SQL
- decide status transitions
- call multiple repositories directly
- expose database field names accidentally as public API contracts

Version public APIs when the frontend or external clients depend on them. Internal admin endpoints can evolve faster, but still need stable request and response shapes once used.

Backend changes that affect frontend behavior must update the HTTP contract and its frontend consumer together. Do not rely on shared Go types as the frontend contract. Keep request/response DTOs explicit, stable, and documented enough for the frontend to implement against.

## 9. Database Guidelines

PostgreSQL is the primary write model.

Rules:

- Use UUID primary keys.
- Store money as integer BDT poisha, never float; convert to taka only for display and explicit settlement rounding.
- Keep `created_at` and `updated_at` on operational tables.
- Prefer application constants for statuses first; add database checks when workflows stabilize.
- Use soft deletion for catalog records where historical orders need references.
- Do not physically delete orders, payments, deliveries, or audit records.
- Add indexes with the query pattern that justifies them.
- Keep migrations reviewable and reversible where possible.
- Use GORM models for application persistence, but keep database behavior explicit through indexes, constraints, migrations, and repository tests.
- Do not use GORM `AutoMigrate` as the source of truth for schema changes. Schema changes must live in migration files.

Database schema should support the domain, but the database is not the only place business rules live.

## 10. Scalability From Day One

Scalable from day one means clear ownership and operational headroom, not premature microservices.

Build for:

- stateless HTTP servers
- connection pooling with sane limits
- request timeouts and graceful shutdown
- structured logging with request IDs
- idempotent commands for payment verification, webhook-like callbacks, and delivery updates
- background workers for slow operations such as production exports, notifications, image processing, and courier sync
- outbox-style event publishing before introducing external message brokers
- read models for admin dashboards when direct transactional queries become expensive
- database indexes based on real admin filters: order status, payment status, delivery status, order type, drop, source platform, and customer phone

Do not split into microservices until a module has independent scaling needs, independent ownership, and a stable interface.

## 11. Testing Strategy

Test at the module interface.

Minimum expectations:

- Type-level rules and helpers: fast unit tests.
- Service methods: tests with fake repositories for business paths.
- Repository methods: integration tests against PostgreSQL.
- HTTP handlers: route tests that assert request/response behavior.
- Critical workflows: end-to-end integration tests through HTTP or services.

Every new workflow should include tests for invalid transitions and failure cases, not only the happy path.

## 12. Naming and Language

Use business language from [business-rules.md](business-rules.md). Prefer precise names:

- `Drop`, not campaign when the workflow is preorder/drop-specific.
- `ProductVariant`, not item, for purchasable size/color/type combinations.
- `PaymentVerification`, not payment success, for manual bKash/Nagad review.
- `Delivery`, not shipping, when tracking courier state.
- `CustomRequest` and `BulkRequest`, not normal checkout orders, until quote approval creates an order.

When a term is unclear, update the business rules or glossary before encoding it deeply in code.

## 13. Development Checklist

Before adding a feature:

- identify the owning module
- write or update the domain rule
- define the service method
- define the smallest repository interface needed by that service method
- implement the repository method
- expose a thin HTTP handler
- add tests at the right level
- update docs when a workflow, state, or invariant changes

Before merging:

- `make test` passes
- repository integration tests pass when persistence changes
- service code does not import Gin
- no handler contains business decisions
- no status transition is hidden in SQL without matching service logic
