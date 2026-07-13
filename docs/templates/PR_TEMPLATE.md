Closes #<issue-number>

# Pull Request Template

## Summary

Provide a concise summary of the change.

## Goal

Explain why this change was needed.

## Scope

List the main functionality included in this PR.

## Out of Scope

List what was intentionally excluded from this PR.

## Architectural Decisions

Describe any relevant design or architectural decisions.

If no architectural decisions were required, state:

> None.

## ADR Compliance

List the ADRs affected by this PR and explain how the implementation complies with them.

If no ADR is affected, state:

> None.

## Validation

Confirm the following before requesting review:

- [ ] `go build ./...`
- [ ] `go test ./...`
- [ ] `go vet ./...`

Include any additional validation performed, if applicable.

## Breaking Changes

If this PR introduces breaking changes, describe them.

Otherwise:

> None.

## Result

Describe the final outcome from a user's perspective.

Include example commands or output when appropriate.

## Notes

Any additional information useful for reviewers.