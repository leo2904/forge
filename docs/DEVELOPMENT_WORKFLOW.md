# DEVELOPMENT_WORKFLOW.md

# Forge Development Workflow

This document describes the standard development process for Forge.

## Guiding Principles

-   The repository is the source of truth.
-   Architecture drives implementation.
-   Every change starts with an Issue.
-   Every Issue is implemented in its own branch.
-   Every implementation starts with a plan.
-   No code is written before the implementation plan is approved.
-   Every Pull Request must be reviewed before merging.

## Workflow

### 1. Create an Issue

Write the specification in:

`docs/issues/000x-<name>.md`

Then create the corresponding GitHub Issue.

### 2. Create a Branch

Example:

``` bash
git checkout -b issue/2-mlx
```

One branch per Issue.

### 3. Start a New AI Conversation

Read, in order:

1.  AGENTS.md
2.  docs/CONTEXT.md
3.  docs/ARCHITECTURE.md
4.  docs/adr/
5.  docs/issues/`<issue>`{=html}.md

Do not write code.

First: - Summarize the task. - Identify architectural concerns. -
Propose the smallest useful implementation plan. - List assumptions or
open questions.

Wait for approval before making changes.

### 4. Review the Plan

Approve or refine the implementation plan before coding.

### 5. Implement

Implement only the approved scope.

Avoid speculative architecture.

### 6. Self Review

Review the implementation before opening a Pull Request.

### 7. Validate

Run:

``` bash
go build ./...
go test ./...
go vet ./...
```

### 8. Open a Pull Request

Use the project PR template.

Include:

-   Summary
-   Goal
-   Scope
-   Out of Scope
-   Architectural Decisions
-   ADR Compliance
-   Validation
-   Breaking Changes
-   Result

Use `Closes #<issue>` whenever applicable.

### 9. Architectural Review

Review:

-   Architecture
-   Dependencies
-   Simplicity
-   ADR compliance

### 10. Merge

Merge the Pull Request.

Then:

-   Delete the remote branch.
-   Update local `main`.
-   Delete the local branch.

## Definition of Done

A change is complete only when:

-   Issue created
-   Branch created
-   Plan approved
-   Implementation complete
-   Validation passes
-   Pull Request reviewed
-   Pull Request merged
-   Issue closed
-   Branch deleted
-   Local `main` updated

## Continuous Improvement

Update this document whenever the development workflow evolves.
