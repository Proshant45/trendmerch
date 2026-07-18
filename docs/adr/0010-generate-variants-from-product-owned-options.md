# ADR 0010: Generate Variants From Product-Owned Options

## Status

Accepted

## Context

The first variant model hard-coded T-shirt dimensions (`tshirt_type`, `size`, `color_name`) and unique identity on that triple. That blocked non-T-shirt merchandising axes, made SKU generation ad hoc, and tied inventory identity to presentation labels that merchandisers often rename.

Admin CRUD for individual variants also made it easy to create inconsistent option sets across a product.

## Decision

Products own generic ordered **Options** and **Option Values**. Product Variants are reconciled from the Cartesian product of active option values.

Rules:

- a product with no options has exactly one **default** variant (`combination_key = 'default'`)
- variants are generated/reconciled atomically when options are configured (`PUT .../products/:id/options`)
- combination count is capped at **100** variants per product
- each product has an immutable **product code**; each variant has an immutable globally unique **SKU** and a stable `combination_key`
- merchandising updates (price override, active flag) use a separate endpoint and do not rewrite option structure
- once a variant identity has been used (orders, inventory movements, reservations), structural option-axis changes that would rewrite that identity are blocked; removing values deactivates variants and preserves history
- the legacy columns (`size`, `color_name`, `color_hex`, `tshirt_type`) were removed after the database reset; ordered option values are the only live presentation source

Presentation types for option values: `text`, `color` (optional swatch), `image` (optional image URL).

## Consequences

Benefits:

- catalog is not hard-coded to T-shirt dimensions
- SKUs remain stable for inventory, labels, and reconciliation
- admin configures options once; the system owns variant matrix consistency

Costs:

- combinatorial explosion must be capped and explained in admin UX
- option reconfiguration is more complex than editing a single variant row
- historical order snapshots still store size/color/type text fields for display of older orders

## Alternatives Considered

### Keep size/color/type columns forever

Fast for T-shirts only; rejects the platform’s need for generic merchandising axes.

### Free-form variant attributes without Cartesian generation

Flexible but easy to create incomplete or inconsistent sellable matrices.

## Related

- Spec: [ready-stock-lifecycle.md](../specs/ready-stock-lifecycle.md)
- Glossary: Product Option, Option Value, Variant Generation, SKU, Product Code in [CONTEXT.md](../../CONTEXT.md)
