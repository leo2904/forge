# ADR-0006 - Operations

## Status

Accepted
2026-07-12

## Context

Forge must execute user intentions independently of transport protocols, client implementations and inference technologies.

Concepts such as HTTP requests, CLI commands or OpenAI messages belong to the infrastructure layer, not to the domain.

## Problem

The domain requires a technology-agnostic execution model that supports queries, state changes and system actions through a common abstraction.

## Decision

Forge defines **Operation** as the fundamental execution unit.

An Operation represents an intention that Forge can execute.

Every Operation produces exactly one **Result**.

`Request` and `Response` are infrastructure concepts and are not part of the domain model.

## Operation Categories

### Query

- Does not modify persistent state.
- May invoke inference.
- May retrieve Knowledge.

### Mutation

- Modifies persistent state.
- Requires explicit authorization.
- Produces persistent changes.

### System

- Operates on Forge itself.
- Covers configuration, diagnostics and runtime management.

## Operation Lifecycle

```text
Created
    ↓
Validated
    ↓
Authorized
    ↓
Dispatched
    ↓
Executed
    ↓
Completed

or

Failed
```

## Result Model

Every Operation returns a Result.

A Result represents the outcome of execution, regardless of the operation category.

## Kernel Responsibility

The Kernel executes Operations.

Infrastructure adapters translate external requests into Operations before they reach the Kernel.

## Principles

- Operations represent intentions.
- Results represent outcomes.
- The domain is protocol independent.
- Persistent changes are always explicit.

## Consequences

- Unified execution model.
- Protocol-independent domain.
- Consistent handling of queries and mutations.

## Alternatives Considered

### Request / Response

Rejected because they belong to infrastructure.

### Technology-specific commands

Rejected because they couple the domain to implementations.

## Related Decisions

- ADR-0001
- ADR-0003
- ADR-0004
- ADR-0005

## Future Work

Define:

- operation catalogue;
- dispatcher;
- application workflows.
