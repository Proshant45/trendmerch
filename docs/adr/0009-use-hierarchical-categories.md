# ADR 0009: Use Hierarchical Categories

## Status

Accepted

## Context

The first catalog used a flat category list. Storefront navigation for a growing T-shirt catalog needs nested taxonomy (for example Apparel → Oversized → Graphics) without forcing every product onto a leaf-only model.

Operators also need to hide an entire branch temporarily (seasonal, policy, or merchandising reasons) without rewriting every product’s category.

## Decision

Model categories as an arbitrary-depth tree.

- `categories.parent_category_id` is a self-referencing nullable foreign key
- slugs remain **globally unique**
- cycles are forbidden (validated in the catalog service)
- each product has **one direct** `category_id` and may attach to any node in the tree
- public parent browsing includes products of descendant categories
- an inactive ancestor hides its branch from public navigation and public product listing without rewriting descendant category or product statuses

Catalog soft-delete and status rules from [ADR 0002](0002-start-with-catalog-admin-management.md) still apply. Product activation requires an **effectively active** category path (category itself active and no inactive ancestor).

## Consequences

Benefits:

- natural storefront taxonomy without multi-category product complexity
- branch-level visibility control via ancestor status
- simple product assignment model (one category FK)

Costs:

- recursive or CTE-backed queries for descendants and effective visibility
- cycle prevention must be enforced on every parent change
- global unique slugs limit reusing the same leaf name under different parents

## Alternatives Considered

### Flat categories only

Insufficient for nested navigation as the catalog grows.

### Many-to-many product categories

More flexible merchandising, but harder activation, filtering, and primary-category semantics for MVP.

### Materialized path or nested sets only

Useful optimizations later; adjacency list with service-level cycle checks is enough for current scale.

## Related

- Spec: [ready-stock-lifecycle.md](../specs/ready-stock-lifecycle.md)
- Glossary: Category in [CONTEXT.md](../../CONTEXT.md)
