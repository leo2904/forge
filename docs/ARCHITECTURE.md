# ARCHITECTURE.md

# Forge Architecture Overview

## Vision

Forge is a local-first AI assistant framework where user knowledge is
independent from AI models and infrastructure.

## Layers

-   Domain
-   Application
-   Infrastructure

## Persistent Domains

-   Identity
-   Projects
-   Knowledge

## Runtime Concepts

-   Operation
-   Result
-   Profile
-   Execution Pipeline
-   Kernel
-   Services
-   Capabilities

## Execution Flow

Operation → Profile → Pipeline → Services → Result

## Profiles

Exactly one Profile per Operation. Profiles are declarative execution
strategies.

## Services

Services implement capabilities behind stable contracts.

## ADR Index

ADR-0001 ... ADR-0015 define the Architecture Baseline v1.0.

The ADRs are the authoritative source for architectural decisions.
