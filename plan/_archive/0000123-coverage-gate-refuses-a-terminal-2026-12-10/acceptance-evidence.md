# Acceptance evidence

## Checks

- `gofumpt`, `golangci-lint`, `govulncheck`, the race test suite, and the file gates passed.
- Coverage is 92.1% against a threshold of 80%.
- The suite ran 834 tests with 0 failures. `go test ./...` also passed in a clean clone.
- The build passed. The archetype check found no gates.
- Self-corrections: 0.

| Requirement | Criterion | Test |
|-------------|-----------|------|
| REQ-001 | AC-1 | `src/cli/coverage_terminal_test.go:15` |
| REQ-001 | AC-2 | `src/cli/gates_test.go:38` |

## Security

No critical or high findings. The overall risk is low.

## Execution

- A call on a pseudo-terminal exited 2 with the usage line in under 1 second.
- A piped call exited 0. A call with no total line exited 1.
- The run observed every criterion.

## Search

The run reported no program as missing.

## Docs edit pass

One cycle on the changelog, with one sentence split. `prose-check.mjs` exited 0 on the 5 changed docs.
