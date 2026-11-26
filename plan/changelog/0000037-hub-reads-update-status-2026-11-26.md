# Changelog (0000037-hub-reads-update-status, 26 Nov 2026)

**Feature:** Hub reads the update status file
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `lifecycle` exports `StatusPath(dir)`, and `ReadStatus` uses it.
- `src/cli/hub.go` takes the hub's status file from `lifecycle.StatusPath`. `ccl hub start` now prints the status that the update job wrote.
- The cli and hub tests use `update.json`. New tests cover the shared path, a written status, and a missing file.
- The hub docs and manifest name `update.json`.
- ADR-0000021 records the decision.

## Why

The hub read `update-status.json`. `lifecycle` wrote `update.json`. No component wrote the first name, so `ccl hub start` never reported an update.

## Deviations

None. The hub prints the raw JSON text. The summary line stays out of scope and blocks nothing.

## Validation results

- `go test -race ./...`, `golangci-lint`, `gofumpt`, `govulncheck`, and `scripts/file-gates.sh` pass.
- 0 critical or high security findings.
- The human checks a real `ccl hub start` after `ccl install`, because it opens a real window.

## Skipped phases

None.
