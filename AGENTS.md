# AGENTS.md

# Forge Agent Guidelines

## Purpose

This repository is designed to be developed collaboratively by humans
and AI coding agents.

This repository is architecture-driven.

Implementation must follow the ADRs.

When architecture and implementation disagree, the ADRs always win.

Do not silently change architectural decisions.

## Source of Truth

Read in this order:

1.  ADRs (`docs/adr/`)
2.  ARCHITECTURE.md
3.  CONTEXT.md

Never invent architecture already covered by an ADR.

An ADR starts as Proposed and becomes Accepted only after the corresponding implementation has been merged into main.

## Core Principles

-   Own your knowledge.
-   Stable domain, replaceable infrastructure.
-   Architecture drives implementation.
-   Prefer composition over inheritance.
-   Keep components small and explicit.
-   Build the smallest useful vertical slice first.
-   Avoid speculative architecture.
-   Implement only what the current milestone requires.
-   Prefer real system boundaries over artificial abstractions.
        When possible, test the actual architectural boundary instead of introducing interfaces, mocks or adapters created solely for testing.
        Test-only abstractions should be introduced only when they provide clear architectural value beyond simplifying tests.

## Go Guidelines

-   Small packages.
-   Small interfaces.
-   Explicit constructors.
-   No `init()`.
-   No hidden dependency injection.
-   No reflection-based frameworks.
-   Avoid package globals.
-   Avoid package internal
-   Avoid package pkg

## Approved Dependencies

-   go-flags
-   godotenv
-   zerolog

Avoid Cobra, Viper and DI frameworks unless an ADR explicitly approves
them.

## Layering

Infrastructure → Application → Domain

Never violate dependency direction.

## Workflow

Every milestone must produce a usable increment.

Every change should:

- compile (`go build ./...`)
- pass `go fmt`
- pass `go vet`
- include tests when appropriate

A milestone is complete only if it delivers a working vertical slice of functionality.

When architecture must change, propose a new ADR instead of silently
modifying the design.

## Development Workflow

Each GitHub Issue should be implemented in a dedicated branch and a dedicated AI conversation.
Do not reuse previous implementation conversations for unrelated work.
The repository is the source of truth, not the conversation history.