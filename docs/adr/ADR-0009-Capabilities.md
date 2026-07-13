# ADR-0009 - Capabilities

## Status

Accepted
2026-07-12

## Context
Profiles define execution strategies but should remain reusable and free from implementation details.

## Problem
Avoid duplicating execution features across Profiles.

## Decision
Forge introduces **Capabilities** as reusable execution features.

Capabilities:
- are declarative;
- expose concepts, not technologies;
- are enabled by a Profile;
- never contain business logic.

## Principles
- Reusable.
- Independent.
- Technology-agnostic.
- Composable inside a Profile.

## Consequences
Profiles remain simple while capabilities evolve independently.

## Alternatives Considered
Embedding capabilities directly into Profiles was rejected.

## Related Decisions
ADR-0008

## Future Work
Capability discovery and lifecycle.
