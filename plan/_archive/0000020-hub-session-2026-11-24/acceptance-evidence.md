# Acceptance evidence - 0000020-hub-session

## Checks

- `gofumpt -l .` printed nothing.
- `golangci-lint run ./...` reported 0 issues.
- `go test -race ./...` passed with 92.2% statement coverage. The gate needs 80%.
- `scripts/coverage-gate.sh 80` and `scripts/file-gates.sh .` passed.
- Self-corrections: 0.

## Security

No critical, high, or medium finding. The register accepts one low finding (S-001). The report is `security-report.md`.

## Execution

The agent built `ccl` and ran its error paths against a temporary `HOME`. It also ran `hub.Install` on a temporary folder and read the three files. The success paths ran against the terminal fake. The real-window run, the `close --all` prompt check, and the macOS CI job are not-verifiable locally.
