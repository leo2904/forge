# ADR-0010 - Services

## Status

Accepted
2026-07-12

## Context
Capabilities require implementations without coupling the Kernel.

## Problem
Define stable contracts for execution features.

## Decision
Forge exposes functionality through Services.

Examples:
- IdentityService
- ProjectService
- KnowledgeService
- InferenceService
- ToolService
- ProfileService

Services expose contracts only.

## Principles
- Stateless when possible.
- Small interfaces.
- Replaceable implementations.
- Single responsibility.

## Consequences
Infrastructure becomes replaceable.

## Alternatives Considered
Technology-specific services were rejected.

## Related Decisions
ADR-0004
ADR-0009

## Future Work
Define Go interfaces.
