# ADR-0012 - Logical vs Physical Model

## Status

Accepted
2026-07-12

## Context
Conceptual and storage models evolve at different rates.

## Problem
Avoid coupling the domain to directory layouts or databases.

## Decision
The logical model is independent from the physical model.

Example:

Logical:
- Identity
- Projects
- Knowledge

Physical:
memory/
  identity/
  projects/
  knowledge/

## Principles
- Physical layout is an implementation detail.
- Domain concepts remain stable.

## Consequences
Storage technologies may change freely.

## Alternatives Considered
Treating directories as domain concepts was rejected.

## Related Decisions
ADR-0002
ADR-0005
