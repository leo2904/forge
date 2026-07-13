## Goal

Replace the dummy inference implementation with a real MLX-backed inference provider.

## Scope

- Integrate MLX.
- Keep the existing contracts unchanged.
- Preserve the current execution pipeline.
- Keep the CLI unchanged.

## Out of Scope

- RAG
- Streaming
- Identity
- Projects
- Knowledge
- Tool execution
- Multiple inference providers

## Acceptance Criteria

- `forge ask "hello"` uses MLX.
- Existing tests continue to pass.
- `go build ./...`
- `go test ./...`
- `go vet ./...`
