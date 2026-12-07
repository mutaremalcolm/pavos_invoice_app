
# ADR 0001: Use a Modular Monolith

## Status
Accepted

## Context
Pavos will begin as an invoicing application with the
potential to become a multi-tenant SaaS product.

The initial system needs clear separation of business
domains without the operational complexity of
distributed services.

## Decision
Use a modular monolith implemented in Go.

The application will run as one deployable backend,
with business domains separated into internal packages.

## Consequences
- Simpler deployment and local development.
- Clear domain boundaries.
- Easier transactional operations.
- Requires discipline to prevent unwanted
  dependencies between domains.
- Individual services can be extracted later if
  there is a genuine architectural need.
