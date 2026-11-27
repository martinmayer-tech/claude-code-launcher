# Acceptance evidence - 0000050-remote-control-setting

## Checks

| Check | Result |
|-------|--------|
| `gofumpt -l .` | clean |
| `golangci-lint run ./...` | 0 issues |
| `govulncheck ./...` | no vulnerabilities |
| `go test -race ./...` | all packages pass, 0 failed |
| `go test ./...` in a clean clone | all packages pass, 0 failed |
| Coverage gate 80% | 90.7% of statements |
| `scripts/file-gates.sh .` | pass |
| Baseline failures | none inherited, none new |
| Self-corrections | 0 |

## Security

No critical or high findings. See `plan/current/security-report.md`.

## Execution evidence

The agent ran the built binary against a temporary `HOME`. `ccl project set`, `ccl project list`, and the JSON list behave as the criteria state. The launch arguments of `ccl open`, `ccl resume`, and `ccl restore` have fake-terminal test coverage. A real Terminal window is `not-verifiable` in this run. See `plan/current/verification-report.md`.

## Docs edit pass

Changed docs: `docs/user-guide.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/dependency-graph.md`, and the changelog. The agent reviewed them inline with no subagent. `prose-check.mjs check` exit code 0.
