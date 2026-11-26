---
title: "Acceptance evidence - 0000037-hub-reads-update-status"
summary: "Checks, security findings, and execution evidence for the PR."
---
# Acceptance evidence

## Checks

- `go vet`, `gofumpt`, and `golangci-lint`: clean.
- `go test -race ./...`: all packages pass. Coverage: lifecycle 89.4%, hub 86.9%, cli 89.4%, against a gate of 80%.
- `scripts/file-gates.sh`, `backlog-index.mjs --check`, `pack-facts.mjs --check`, `prose-check.mjs check`, and `consistency-check.mjs`: pass.
- `govulncheck`: no vulnerabilities found.
- The pack suite (`ravintio-zero/tests/run-tests.sh`): stopped after 44 suite files, because it takes about 2 hours and CI does not run it. See `plan/current/baseline-failures.md`.
- Self-correction cycles: 0.

## Security

0 critical or high findings. 1 low finding. See `plan/current/security-report.md`.

## Execution evidence

- 5 new or changed tests pass with `-race`. They write a status, run `ccl hub start` with fakes, and check the output and the path.
- Not verifiable here: a real `ccl hub start` opens a real Terminal window. The human runs it after `ccl install`.

## Docs edit pass

`prose-check.mjs check` exited 0 for the 4 changed user-facing docs. 0 fix cycles.
