# ADR 0001: Modular Monolith With Clean Repository Seams

## Status

Accepted. Repository layout superseded by [the monorepo decision](../../../../docs/monorepo.md); the modular monolith decision remains in force.

## Context

TrendMerch is starting as a Bangladesh-focused social-commerce T-shirt platform. The core workflows include ready-stock products, preorder drops, custom requests, bulk requests, manual payments, COD, manual courier delivery, production tracking, and admin operations.

The system needs to stay simple enough for fast MVP development, but the domain already has separate workflows with different rules and lifecycle states. If the code is organized only around handlers, database tables, and generic services, order, payment, delivery, stock, drop, and production rules will quickly become tangled.

The frontend will be a separate Next.js repository. That makes the HTTP API contract an important seam: backend request and response DTOs must be explicit and stable enough for the frontend to consume without sharing backend code.

## Decision

Build the backend as one Go deployable using a domain-driven modular monolith.

Each business capability will live in an `internal/<module>` package following a flat four-file pattern:

- `types.go`
- `repository.go`
- `service.go`
- `handler.go`

Non-trivial modules may also add `errors.go`, focused helpers, adapters, and tests. Repository interfaces are owned by the module service that uses them. PostgreSQL implementations live behind those interfaces, usually in the same `repository.go` file until size justifies splitting.

The architecture guideline for implementation lives in [architecture-guidelines.md](../architecture-guidelines.md).

## Consequences

Benefits:

- one deployment and one database while the product is young
- clearer ownership of business rules
- easier testing through service and repository seams
- lower cost to extract a module later if operational pressure justifies it
- reduced risk of handlers and SQL becoming the business logic layer

Costs:

- more package discipline than a simple CRUD layout
- small features usually touch `types.go`, `repository.go`, `service.go`, and `handler.go`
- module boundaries must be actively maintained during reviews
- cross-module workflows need explicit orchestration instead of hidden table updates

## Alternatives Considered

### Layered CRUD monolith

This is faster at the beginning, but it tends to spread business rules across handlers, services, and SQL updates. That is risky for TrendMerch because payment, delivery, preorder, stock, and production states must remain separate but coordinated.

### Microservices from day one

This would create operational overhead before the team has stable module interfaces or independent scaling needs. The current better trade-off is a modular monolith with strong internal seams.

### Single generic repository layer

A generic repository package would reduce boilerplate, but it would make repositories table-shaped and push business-specific query intent out of the interface. Module-owned repositories give better locality and testability.
