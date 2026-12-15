# Acceptance evidence

## Checks

- `gofumpt`, `golangci-lint`, `govulncheck`, `go vet`, and the race tests of `registry` and `cli` passed.
- Coverage is 92.1% against a threshold of 80%.
- `go test ./...` passed in a clean clone. The archetype check found no gates.
- Self-corrections: 0.

| Requirement | Criterion | Test |
|-------------|-----------|------|
| REQ-001 | AC-1, AC-2 | `src/registry/external_test.go:212` |
| REQ-001 | AC-3 | `src/registry/external_test.go:235` |
| REQ-002 | AC-1 | `src/registry/reconcile_test.go:363` |
| REQ-002 | AC-2 | `src/registry/reconcile_test.go:376` |
| REQ-002 | AC-3 | `src/registry/reconcile_test.go:406` |

## Security

No critical or high findings. The overall risk is low.

## Execution

- The real `ps` probe returned the tty and command line of a process on a tty, and `??` for one with none.
- `ccl list` exited 0 against the real registry.
- One criterion is not-verifiable: a resumed conversation inside a live ccl window. The chart row for step 1 names a local check for it. The human can run it after the install.

## Search

The run reported no program as missing.

## Docs edit pass

The run used `prose-check.mjs` on the 5 changed docs and it exited 0. The run dispatched no subagent for the edit pass.
