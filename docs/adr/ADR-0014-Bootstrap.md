# ADR-0014 - Bootstrap

## Status

Accepted
2026-07-12

## Context
Forge requires a deterministic startup sequence.

## Problem
Create all runtime components explicitly.

## Decision

Bootstrap is responsible for:

- Load configuration.
- Build services.
- Build Kernel.
- Discover Profiles.
- Start execution.

Dependency injection frameworks are not used.

## Principles
- Explicit construction.
- Deterministic startup.
- Fail fast.

## Consequences
Startup remains understandable and debuggable.

## Alternatives Considered
Reflection-based dependency injection was rejected.

## Related Decisions
ADR-0010
ADR-0013
