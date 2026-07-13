# ADR-0001 - Personal AI Platform Architecture

## Status

Accepted
2026-07-12

## Context
Forge is intended to be a long-lived personal knowledge platform. AI models and inference engines evolve rapidly, therefore the architecture must remain independent from any particular technology.

## Problem
Avoid vendor lock-in while preserving the user's knowledge over time.

## Decision
Forge is built around modular, replaceable components.

Core principles:

- User owns all data.
- Composition over inheritance.
- Open formats whenever possible.
- Stable contracts.
- OpenAI-compatible APIs where practical.
- Models and inference engines are replaceable.

The true assets of Forge are Identity, Projects and Knowledge.

## Principles

- User owns the data.
- Components are replaceable.
- Open formats.
- Git-friendly.
- Long-term maintainability.

## Consequences

- Models become implementation details.
- Persistent information survives technology changes.

## Alternatives Considered

A monolithic AI application was rejected because it couples data to specific technologies.

## Related Decisions

- ADR-0002
- ADR-0003
- ADR-0004
- ADR-0005

## Future Work

Define services, storage and implementation details.
