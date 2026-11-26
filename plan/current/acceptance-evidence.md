---
title: "Acceptance evidence - 0000039-hub-supervisor-stops"
summary: "Checks, security findings, and execution evidence for the PR."
---
# Acceptance evidence

## Checks

- `go vet`, `gofumpt`, and `golangci-lint`: clean.
- `go test -race ./...`: all packages pass. Total coverage 90.4%, against a gate of 80%.
- `scripts/file-gates.sh` and `govulncheck`: pass.
- The pack suite (`ravintio-zero/tests/run-tests.sh`): not run, because it takes about 2 hours and CI does not run it. See `plan/current/baseline-failures.md`.
- Self-correction cycles: 0.

## Security

0 critical or high findings. 1 low finding. See `plan/current/security-report.md`.

## Execution evidence

- 12 new or changed tests pass with `-race`. They cover the stop after 3 starts, the 2-hour window count, the clear, the window close, and the report.
- The built binary printed the stopped state and exited 0 in text and JSON.
- Not verifiable here: a real failed start opens a real Terminal window. The human checks it after `ccl install`.

## Docs edit pass

`prose-check.mjs check` exited 0 for the 6 changed docs. 0 fix cycles.
