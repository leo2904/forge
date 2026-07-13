# Forge

> **Own your knowledge.**

Forge is a local-first AI framework built around a simple principle:

**Your knowledge should outlive any AI model.**

Models, inference engines, and infrastructure are replaceable.
Your knowledge is not.

> **Knowledge first. Models second.**

## Principles

- Local-first
- Model-agnostic
- Modular by design
- Architecture-driven
- Knowledge-centric

## Documentation

Project documentation is available under the `docs/` directory.

## Local Inference

Forge executes inference through an external runner configured with
`FORGE_INFERENCE_RUNNER`.

The runner contract is intentionally minimal:

- stdin: prompt text
- stdout: generated text
- stderr: diagnostics
- exit code: success or failure

Example:

```sh
FORGE_INFERENCE_RUNNER=/path/to/runner forge ask "hello"
```
