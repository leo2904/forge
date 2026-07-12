# ADR-0016: External Inference Runner Contract

## Status

Accepted
2026-07-12

## Context

Forge is designed around the principle that inference engines are
replaceable infrastructure.

The first production inference provider will be MLX. A direct
integration from Forge to MLX-specific commands, arguments, or runtime
details would unnecessarily couple the application to a particular
implementation.

Future providers (e.g. Ollama, OpenAI-compatible servers, or other local
runtimes) should be introduced without modifying the application or
domain layers.

## Decision

Forge will integrate external inference engines through a **runner
executable**.

The application communicates with a runner using a minimal process
contract:

-   **stdin:** prompt
-   **stdout:** generated text
-   **stderr:** diagnostics
-   **exit code:** success or failure

Forge will invoke the runner through the existing `InferenceService`
abstraction.

The application must not depend on provider-specific command-line
arguments, Python modules, or runtime details.

## Consequences

### Positive

-   Keeps MLX-specific logic entirely within the infrastructure layer.
-   Preserves the existing application contracts.
-   Makes inference providers replaceable without changing the execution
    pipeline.
-   Simplifies future support for additional providers.
-   Keeps startup explicit and deterministic.

### Negative

-   Introduces a small process boundary.
-   External runner binaries must be installed and managed.
-   Process startup adds some overhead compared to an in-process
    integration.

## Alternatives Considered

### Direct MLX CLI invocation

Rejected because Forge would become coupled to MLX command-line
semantics.

### Embedded Python

Rejected because it tightly couples the application to Python runtime
management.

### Native Go bindings

Rejected due to ecosystem maturity, portability, and maintenance
concerns.

### Long-running sidecar service

Deferred.

A sidecar may become appropriate if process startup latency becomes a
demonstrated problem. The runner contract allows this change without
affecting the application architecture.

## Related ADRs

-   ADR-0001 --- Replaceable inference providers.
-   ADR-0004 --- Stable service contracts.
-   ADR-0007 --- Deterministic execution pipeline.
-   ADR-0013 --- Dependency direction.
-   ADR-0014 --- Explicit bootstrap.
