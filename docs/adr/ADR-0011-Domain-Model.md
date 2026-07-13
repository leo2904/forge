# ADR-0011 - Domain Model

## Status

Accepted
2026-07-12

## Context
The ubiquitous language is established.

## Problem
Define the core domain concepts.

## Decision

### Entities
- Identity
- Project
- Knowledge
- Profile

### Value Objects
- Operation
- Result
- Context
- Prompt
- Citation

### Services
Defined by ADR-0010.

## Principles
The domain is independent of transport, storage and inference.

## Consequences
Clear separation between domain and infrastructure.

## Alternatives Considered
Infrastructure-driven models were rejected.

## Related Decisions
ADR-0005
ADR-0006
ADR-0010

## Future Work
Domain invariants.
