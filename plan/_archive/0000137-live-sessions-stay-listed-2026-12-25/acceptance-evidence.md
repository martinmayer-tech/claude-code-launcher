# Acceptance evidence

## Checks

- `gofumpt`, `golangci-lint`, `govulncheck`, `go vet`, and `go test -race ./...` passed.
- Coverage is 92.1% against a threshold of 80%.
- In a clean clone, `go test -race ./...` passed. The pack suite showed 58 inherited failures and no new one.
- The archetype check found no gates.
- Self-corrections: 1. A review found that a second reconcile returned an older exited row beside the live one. Commit `2ffd535` fixed it.

| Requirement | Criterion | Test |
|-------------|-----------|------|
| REQ-001 | AC-1 | checksum of the real `sessions.json` across `go test -race ./...` |
| REQ-001 | AC-2 | `src/cli/main_test.go:15` |
| REQ-002 | AC-1 | `src/registry/reconcile_test.go:434` |
| REQ-002 | AC-2 | `src/registry/reconcile_test.go:407` |
| REQ-002 | AC-3 | `src/registry/reconcile_test.go:457`, `src/registry/reconcile_test.go:486` |
| REQ-003 | AC-1 | `src/registry/external_test.go:327` |
| REQ-003 | AC-2 | `src/registry/external_test.go:345` |

## Security

No critical or high findings. The overall risk is low.

## Execution

- The branch binary ran `ccl list` on a copy of the real session data. It returned the row `claude-code-launcher-4` to `running`. `ccl` 0.36.5 left it `exited`.
- With the rows for that id moved to an unused tty, the branch binary listed the session as external. `ccl` 0.36.5 hid it.
- One criterion is not-verifiable before the merge: the real row after install. The human can run `ccl list` after `scripts/install.sh`.

## Search

The run reported no program as missing.

## Docs edit pass

`prose-check.mjs` exited 0 on the 7 changed docs. The run dispatched no subagent for the edit pass, because the docs changed by one stamp line or one or two sentences each.
