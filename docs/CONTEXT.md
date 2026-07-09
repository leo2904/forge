# CONTEXT.md

# Current Project Status

## State

-   Architecture Baseline v1.0 completed.
-   ADR-0001 through ADR-0015 written.
-   Implementation has not started.
-   Prototype implementation was discarded.
-   Restart from a clean bootstrap.

## Read First

1.  AGENTS.md
2.  ARCHITECTURE.md
3.  docs/adr/

## Current Goal

Implement the first production-quality bootstrap.

Deliver:

-   go.mod
-   Taskfile.yml
-   configuration
-   logging
-   kernel
-   execution pipeline
-   dummy inference
-   CLI (`forge ask`)
-   tests

## Target

First usable command:

`forge ask "hello"`

followed by MLX integration.
