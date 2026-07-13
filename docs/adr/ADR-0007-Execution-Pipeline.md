# ADR-0007 - Execution Pipeline

## Status

Accepted
2026-07-12

## Context

ADR-0006 introduced **Operation** as the fundamental execution unit of Forge.

The next architectural decision is defining how an Operation is executed,
independently of any transport protocol, inference engine or storage
implementation.

## Problem

Forge requires a deterministic execution model that coordinates services
without coupling them together.

## Decision

Every Operation is executed through a fixed pipeline coordinated by the Kernel.

The Kernel orchestrates the pipeline but contains no business logic.

## Execution Pipeline

```text
Operation
    │
    ▼
Validate
    │
    ▼
Resolve Profile
    │
    ▼
Resolve Identity
    │
    ▼
Resolve Project
    │
    ▼
Resolve Knowledge (optional)
    │
    ▼
Assemble Context
    │
    ▼
Execute
    │
    ▼
Post Process
    │
    ▼
Result
```

## Execution State

The pipeline operates on a temporary **Execution State**.

The Execution State is created when an Operation starts and discarded when the
Result is produced.

It is not a persistent domain.

Each pipeline stage receives the current Execution State and returns the
updated state.

## Pipeline Stages

Each stage:

- has a single responsibility;
- depends only on stable contracts;
- can be replaced independently;
- may stop execution by returning a Result.

## Kernel Responsibility

The Kernel:

- starts the pipeline;
- coordinates stage execution;
- manages execution flow;
- returns the final Result.

The Kernel does not implement business logic.

## Principles

- Deterministic execution.
- Single responsibility per stage.
- Replaceable stages.
- Explicit execution flow.
- Business logic belongs to stages, not to the Kernel.

## Consequences

- The execution model remains independent of infrastructure.
- New stages can be introduced with minimal impact.
- Optional capabilities (for example Knowledge resolution) can be enabled or disabled without changing the overall architecture.

## Alternatives Considered

### Monolithic Kernel

Rejected because it concentrates business logic and increases coupling.

### Event-driven internal workflow

Rejected because it makes execution flow harder to reason about and debug.

## Related Decisions

- ADR-0003 — Kernel
- ADR-0004 — Contracts and Interfaces
- ADR-0005 — Persistent Domains
- ADR-0006 — Operations

## Future Work

Define:

- pipeline stage contracts;
- profile-driven pipeline configuration;
- service implementations.
