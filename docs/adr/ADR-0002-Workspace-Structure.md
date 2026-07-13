# ADR-0002 - Workspace Structure

## Status

Accepted
2026-07-12

## Context

Forge requires a predictable physical workspace.

## Problem

Separate the conceptual model from the physical layout.

## Decision

Example layout:

```text
forge/
├── memory/
│   ├── identity/
│   ├── projects/
│   └── knowledge/
├── profiles/
├── config/
├── models/
├── cache/
├── logs/
├── scripts/
└── tmp/
```

`memory/` is only a physical container.

The conceptual domains are Identity, Projects and Knowledge.

## Principles

- One responsibility per directory.
- Physical layout does not define the domain model.

## Consequences

Storage implementations may change without affecting the architecture.

## Alternatives Considered

Keeping `projects/` outside `memory/` was rejected.

## Related Decisions

ADR-0001, ADR-0005

## Future Work

Define storage implementations.
