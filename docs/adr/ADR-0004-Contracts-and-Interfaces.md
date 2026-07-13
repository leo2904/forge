# ADR-0004 - Contracts and Interfaces

## Status

Accepted
2026-07-12

## Context

Components must remain independent.

## Problem

Implementations change faster than architecture.

## Decision

The Kernel depends only on service contracts.

Core services include:

- IdentityService
- ProjectService
- KnowledgeService
- InferenceService
- ProfileService
- ToolService
- PromptService
- ConversationService
- ConfigurationService

## Principles

- Small interfaces.
- Capability-oriented.
- Mockable.
- Technology independent.

## Consequences

Replacing MLX, Ollama or another implementation requires no architectural changes.

## Alternatives Considered

Technology-specific interfaces were rejected.

## Related Decisions

ADR-0001
ADR-0003
ADR-0005

## Future Work

Define Go interfaces.
