# ADR-0005 - Persistent Domains

## Status

Accepted
2026-07-12

## Context

Forge must retain user information across sessions while remaining
modular, predictable and independent of any specific storage technology.

The previous concept of a generic "Memory" proved too broad. Different
kinds of persistent information have different lifecycles,
responsibilities and access patterns.

## Problem

A single persistence domain encourages mixing unrelated concepts such
as:

-   user identity;
-   project context;
-   reference documentation.

This makes evolution, maintenance and reasoning more difficult.

## Decision

Forge defines exactly three persistent domains:

-   Identity
-   Projects
-   Knowledge

Every persistent piece of information belongs to one, and only one,
domain.

The physical storage layout is an implementation detail.

## Domain Definitions

### Identity

Answers the question:

> Who is the user?

Examples:

-   preferences
-   hardware
-   development conventions
-   working style
-   languages
-   long-term technical choices

Identity changes infrequently and is never indexed using RAG.

------------------------------------------------------------------------

### Projects

Answers the question:

> What is the user currently working on?

Examples:

-   Forge
-   Inventory Auditor
-   Safident
-   CSV Toolkit

Projects are active, evolving contexts.

------------------------------------------------------------------------

### Knowledge

Answers the question:

> What reference information is available?

Examples:

-   Go documentation
-   ClickHouse
-   Oracle
-   CIE-10-ES
-   CIMA
-   Technical manuals

Knowledge represents information about the outside world and is the only
domain intended for retrieval through RAG.

## Principles

### P1. Single Ownership

A piece of information belongs to one domain only.

### P2. Domain Independence

Domains never modify each other directly.

The Kernel coordinates all interactions.

### P3. Dedicated Services

Each domain exposes its own service.

Examples:

-   IdentityService
-   ProjectService
-   KnowledgeService

No generic MemoryService exists.

### P4. Different Lifecycles

Each domain evolves independently.

-   Identity: years
-   Projects: weeks or months
-   Knowledge: continuously

### P5. Explicit Persistence

Forge never persists information automatically.

It may propose a change, but the user always decides whether the
information becomes part of a persistent domain.

### P6. Physical Storage Is Not the Domain Model

The conceptual model is independent of the storage layout.

A possible implementation is:

``` text
memory/
├── identity/
├── projects/
└── knowledge/
```

The directory structure is an implementation detail and may evolve
without changing the conceptual architecture.

## Consequences

-   Clear separation of responsibilities.
-   Simpler reasoning about persistent information.
-   Easier replacement of storage implementations.
-   Reduced RAG complexity.
-   Stronger architectural consistency.

## Alternatives Considered

### Generic Memory

Rejected because it mixes concepts with different responsibilities and
lifecycles.

### Automatic Learning

Rejected because it reduces predictability and user control.

## Related Decisions

-   ADR-0001 --- Personal AI Platform Architecture
-   ADR-0002 --- Workspace Structure
-   ADR-0003 --- Kernel
-   ADR-0004 --- Contracts and Interfaces

## Future Work

Future ADRs will define:

-   internal structure of each domain;
-   versioning strategy;
-   synchronization;
-   storage implementations.
