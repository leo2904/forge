# Forge Architecture Baseline v1.0

## Review Status

Architecture review completed.

## Scope

This review covers ADR-0001 through ADR-0015.

## Consistency Review

### Terminology

Validated.

Canonical terms:

- Kernel
- Operation
- Result
- Profile
- Capability
- Service
- Identity
- Project
- Knowledge
- Execution Pipeline

No conflicting terminology detected.

---

### Layering

Validated.

Architecture layers:

1. Domain
2. Application
3. Infrastructure

Dependency direction is consistent with ADR-0013.

---

### Responsibilities

Validated.

Kernel:
- orchestrates only.

Profiles:
- configure execution.

Capabilities:
- describe reusable execution features.

Services:
- expose contracts.

Persistent Domains:
- Identity
- Projects
- Knowledge

No major responsibility overlaps detected.

---

### ADR Flow

0001 Architecture
    ↓
0002 Workspace
    ↓
0003 Kernel
    ↓
0004 Contracts
    ↓
0005 Persistent Domains
    ↓
0006 Operations
    ↓
0007 Execution Pipeline
    ↓
0008 Profiles
    ↓
0009 Capabilities
    ↓
0010 Services
    ↓
0011 Domain Model
    ↓
0012 Logical vs Physical Model
    ↓
0013 Dependency Rules
    ↓
0014 Bootstrap
    ↓
0015 Configuration

The sequence is coherent.

---

## Open Decisions

The following topics remain intentionally open:

- Profile file format
- Configuration file format
- Service discovery implementation
- Storage implementations
- Inference engine implementations
- Tool protocol (MCP or alternatives)

These belong to implementation, not architecture.

---

## Architecture Baseline

ADR-0001 through ADR-0015 define the Architecture Baseline v1.0 of Forge.

Future architectural changes should be introduced through new ADRs rather than modifying accepted decisions.

## Acceptance Recommendation

The following ADRs are recommended to move from Proposed to Accepted:

- ADR-0001
- ADR-0002
- ADR-0003
- ADR-0004
- ADR-0005
- ADR-0006
- ADR-0007
- ADR-0008
- ADR-0009
- ADR-0010
- ADR-0011
- ADR-0012
- ADR-0013
- ADR-0014
- ADR-0015

## Next Milestone

Begin implementation of Sprint 1 using the accepted architecture as the reference.
