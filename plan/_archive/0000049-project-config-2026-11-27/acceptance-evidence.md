# Acceptance evidence - 0000049-project-config

## Checks

| Check | Result |
|-------|--------|
| `gofumpt -l .` | clean |
| `golangci-lint run ./...` | 0 issues |
| `govulncheck ./...` | no vulnerabilities |
| `go test -race ./...` in a clean clone | all packages pass, 0 failed |
| Coverage gate 80% | 90.7% of statements |
| `scripts/file-gates.sh .` | pass |
| Baseline failures | none inherited, none new |
| Self-corrections | 1 (two lint findings in `src/projects/trust.go` and `trust_test.go`, fixed in `d4103ea`) |

## Security

No critical or high findings. See `plan/current/security-report.md`.

## Execution evidence

The agent ran the built binary against a temporary `HOME`. Trust failures, list, JSON list, remove, and the bad-name case behave as the criteria state. The first-session open is `not-verifiable` against a real Terminal and has fake-terminal test coverage. See `plan/current/verification-report.md`.

## Docs edit pass

Changed docs: `docs/user-guide.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `docs/dependency-graph.md`, and the changelog. 1 cycle. `prose-check.mjs check` exit code 0.
