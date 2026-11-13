# ADR 0013: Use Product-Owned Specification Records

## Status

Accepted

## Context

Products previously stored apparel-oriented fields such as fabric, GSM, fit, and print method directly on the universal Product record. That shape could not describe caps, bags, mugs, posters, or future merchandise without repeatedly changing the Product schema. Product Options were not a substitute because they create purchasable Variant identities, while Content Sections are long-form storefront blocks.

## Decision

Store optional ordered **Product Specifications** as separate records owned by one Product. Each record has a case-insensitively unique label and a plain-text display value. Specifications are presentation facts only: they do not generate Variants, affect Product Activation, or define reusable category templates. Admins manage them after Product creation through individual CRUD operations and an atomic full-list reorder operation; Product detail responses expose the ordered array while Product lists omit it.

## Consequences

The fixed merchandise-dependent columns are removed from Products. A future filtering or comparison system may introduce reusable typed definitions, but it must remain distinct from these V1 display specifications and from Product Options.
