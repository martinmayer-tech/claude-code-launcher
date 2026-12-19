# Acceptance evidence

## Checks

- `gofumpt`, `golangci-lint`, `govulncheck`, the race tests of `registry` and `cli`, and the file gates passed.
- Coverage is 92.2% against a threshold of 80%.
- `go test ./...` passed in a clean clone. The baseline lists no failing suite.
- The build passed. The archetype check found no gates.
- Self-corrections: 0.

| Requirement | Criterion | Test |
|-------------|-----------|------|
| REQ-001 | AC-1 | `src/registry/restart_test.go:222` |
| REQ-001 | AC-2 | `src/registry/restart_test.go:273` |
| REQ-001 | AC-3 | `src/registry/restart_test.go:254` |

## Security

No critical or high findings. The overall risk is low.

## Execution

- Each criterion ran as a named Go test against fake listers.
- The new tests failed before the code change and passed after it.
- A real reboot is `not-verifiable` here. The human records that run.

## Search

The run reported no program as missing.

## Docs edit pass

`prose-check.mjs` exited 0 on the changed docs. No fresh-context subagent reviewed them, because the edits add 7 short lines.
