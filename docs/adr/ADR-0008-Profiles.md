# ADR-0008 - Profiles

## Status

Accepted
2026-07-12

## Context

ADR-0007 defines the execution pipeline.

Forge requires a mechanism to configure how an Operation is executed without
changing the pipeline itself.

## Problem

Execution behaviour must be configurable while preserving a deterministic and
technology-independent execution model.

## Decision

A **Profile** defines a complete execution strategy.

Each Operation is executed using exactly one Profile.

Profiles are declarative, persistent and versionable.

## Responsibilities

A Profile configures concepts, not implementations.

Examples include:

- Identity sources
- Project sources
- Knowledge sources
- Enabled pipeline stages
- Available capabilities
- Prompt strategy
- Inference strategy

Profiles never contain business logic.

## Execution

The selected Profile becomes part of the Execution State.

The Kernel resolves the Profile before executing the pipeline.

## Principles

### P1. One Profile per Operation

Every Operation executes under exactly one Profile.

### P2. Complete Strategy

A Profile represents a complete execution strategy.

Profiles are never composed together.

### P3. Declarative

Profiles define configuration only.

They never contain executable logic.

### P4. Technology Independent

Profiles reference concepts and capabilities, not products or vendors.

### P5. Versionable

Profiles are persistent assets and should be tracked using version control.

## Capabilities

Profiles may declare capabilities.

Capabilities provide reusable execution features without requiring Profile
composition.

Capabilities are defined in a separate ADR.

## Consequences

- Deterministic execution.
- Simple Profile selection.
- Clear separation between execution strategy and implementation.
- Future extensibility through capabilities.

## Alternatives Considered

### Multiple Active Profiles

Rejected because it introduces configuration conflicts and increases Kernel
complexity.

### Profiles with Embedded Logic

Rejected because it couples configuration and behaviour.

## Related Decisions

- ADR-0003 — Kernel
- ADR-0005 — Persistent Domains
- ADR-0006 — Operations
- ADR-0007 — Execution Pipeline

## Future Work

Define:

- Capability model.
- Profile storage format.
- Profile discovery and selection.
