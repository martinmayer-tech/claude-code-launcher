# Acceptance evidence - 0000052-session-tui

## Checks

| Check | Result |
|-------|--------|
| `gofumpt -l .` | clean |
| `golangci-lint run ./...` | 0 issues |
| `govulncheck ./...` | 0 affected calls. One module-level advisory for Windows code. |
| `go test -race ./...` | all packages pass, 0 failed |
| `go test ./...` in a clean clone | all packages pass, 0 failed |
| Coverage gate 80% | 89.9% of statements |
| `scripts/file-gates.sh .` | pass |
| Baseline failures | none inherited, none new |
| Self-corrections | 1 (the first frame showed an empty state) |

## Security

No critical or high findings. See `plan/current/security-report.md`.

## Execution evidence

The agent ran the built binary in a pseudo terminal. The TUI drew both lists, showed a seeded project with its setting, handled the empty state, and quit with exit 0. `ccl --help`, `ccl --json`, and a piped `ccl` print help. A piped `ccl tui` exits 1. A real Terminal window is `not-verifiable` in this run. See `plan/current/verification-report.md`.

## Docs edit pass

Changed docs: `docs/user-guide.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/dependency-graph.md`, `docs/decisions-index.md`, `THIRD_PARTY_LICENSES.md`, and the `tui` and `cli` docs. A fresh-context subagent reviewed them. `prose-check.mjs check` exit code 0.
