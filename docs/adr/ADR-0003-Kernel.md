# ADR-0003 - Kernel

## Status

Accepted
2026-07-12

## Context

Forge requires a single coordinator between clients and services.

## Problem

Avoid coupling clients directly to models, storage or knowledge.

## Decision

The Kernel orchestrates:

- Profile selection
- Identity loading
- Project loading
- Knowledge retrieval
- Context construction
- Inference
- Post-processing

The Kernel owns no persistent data.

## Principles

- Coordinates only.
- Depends on contracts.
- Technology agnostic.

## Consequences

All components remain replaceable.

## Alternatives Considered

Clients talking directly to inference providers were rejected.

## Related Decisions

ADR-0001, ADR-0004, ADR-0005

## Future Work

Define internal request pipeline.
