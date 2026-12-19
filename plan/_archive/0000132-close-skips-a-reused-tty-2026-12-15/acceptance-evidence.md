# Acceptance evidence

## Checks

- `gofumpt`, `golangci-lint`, `govulncheck`, the race tests of `sessions` and `cli`, and the file gates passed.
- Coverage is 92.2% against a threshold of 80%. The `sessions` package holds 89.1%.
- `go test ./...` passed in a clean clone. The baseline lists no failing suite.
- The build passed. The archetype check found no gates.
- Self-corrections: 0.

| Requirement | Criterion | Test |
|-------------|-----------|------|
| REQ-001 | AC-1 | `src/sessions/close_test.go:501` |
| REQ-001 | AC-2 | `src/sessions/close_test.go:517`, `src/sessions/close_test.go:530` |
| REQ-001 | AC-3 | `src/sessions/close_test.go:544` |

## Security

No critical or high findings. The overall risk is low.

## Execution

- Each criterion ran as a named Go test against the terminal fake.
- The new reused-tty test failed before the code change and passed after it.
- A real Terminal window is `not-verifiable` here. It needs an Automation grant, and the human records that run.

## Search

The run reported no program as missing.

## Docs edit pass

`prose-check.mjs` exited 0 on the 10 changed docs. No fresh-context subagent reviewed them, because the edits add 8 short lines.
