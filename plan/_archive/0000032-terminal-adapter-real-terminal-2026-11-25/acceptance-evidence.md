---
title: "Acceptance evidence - 0000032-terminal-adapter-real-terminal"
summary: "Checks, security findings, and execution evidence for the PR."
---
# Acceptance evidence

## Checks

- `go vet`, `gofmt`, `gofumpt`, and `golangci-lint`: clean.
- `go test -race ./...`: all packages pass. Statement coverage is 90.4%, against a gate of 80%.
- `scripts/file-gates.sh`, `backlog-index.mjs --check`, `pack-facts.mjs --check`, `consistency-check.mjs`: pass.
- `govulncheck`: not installed on this machine. CI runs it.
- The pack suite (`ravintio-zero/tests/run-tests.sh`): stopped after 55 of 425 files, because CI does not run it. See `plan/current/baseline-failures.md`.
- Self-correction cycles: 0.

## Security

0 critical or high findings. 4 low findings. See `plan/current/security-report.md`.

## Execution evidence

- `CCL_E2E=1 go test ./src/terminal` passed on the MacBook and left no window open.
- `list.applescript` ended in 0.09 seconds with 14 windows. The baseline was 29 seconds with 9 windows.
- The built `ccl probe terminal` returned `ok`.
- Not verifiable here: `ccl doctor` reports `ok` only after `ccl install` copies the new binary. The human runs both.
- Five test windows hold an unanswered close confirmation from attempts before the fix. The human dismisses them. Ids: 1035, 1040, 1043, 1046, 1049.

## Docs edit pass

`prose-check.mjs check` exited 0 for the 12 changed docs. 1 cycle.

## Deviation

The real-Terminal run found that a window with a running program ignores `close`. The step added REQ-006 and ADR-0000020.
