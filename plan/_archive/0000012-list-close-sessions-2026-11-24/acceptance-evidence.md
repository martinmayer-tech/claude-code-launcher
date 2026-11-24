# Acceptance evidence - 0000012-list-close-sessions

## Checks

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 92.0% statement coverage. The gate needs 80%.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
- Self-corrections: 0.

## Security

No critical, high, or medium finding. The register accepts two low findings (S-003 and S-006). The report is `security-report.md`.

## Execution

The agent built `ccl` and ran its list, usage, and error paths against a temporary home. The success paths of close ran against the terminal fake, a fake process list, and a fake clock. The real-window run and the macOS CI job are not-verifiable locally.
