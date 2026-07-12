# ADR-0015 - Configuration

## Status

Accepted
2026-07-12

## Context
Forge must be configurable without affecting the domain.

## Problem
Separate configuration from behaviour.

## Decision

Configuration defines:

- runtime options;
- paths;
- defaults;
- enabled features.

Configuration never contains business logic.

## Principles
- Declarative.
- Versionable.
- Environment-independent where possible.

## Consequences
Configuration changes do not modify architecture.

## Alternatives Considered
Configuration embedded in code was rejected.

## Related Decisions
ADR-0008
ADR-0014

## Future Work
Configuration sources and precedence.
