# ADR-0013 - Dependency Rules

## Status

Accepted
2026-07-12

## Context
Long-term maintainability depends on controlled dependencies.

## Problem
Prevent architectural erosion.

## Decision

Dependency direction:

Infrastructure -> Application -> Domain

The Domain depends on nothing.

No circular dependencies are allowed.

## Principles
- Dependencies point inward.
- Domain is isolated.
- Contracts separate layers.

## Consequences
Testing and replacement become simpler.

## Alternatives Considered
Layer violations were rejected.

## Related Decisions
ADR-0004
ADR-0011
