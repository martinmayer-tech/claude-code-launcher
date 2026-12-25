---
title: "Changelog: 0000137 - Live sessions stay listed"
summary: "The cli tests use a temporary home, and an exited row returns for its own live session."
status: "active"
version: "1.0.0"
---

# Changelog (0000137-live-sessions-stay-listed, 25 Dec 2026)

**Feature:** Live sessions stay listed
**Version:** 0.36.6
**PR:** 111

## What changed

- `TestMain` in `src/cli` sets `HOME` and `CLAUDE_CONFIG_DIR` to a temporary folder. It stops the package when the ccl data folder resolves outside that folder.
- `newJobEnv` in `src/cli/snapshot_test.go` also replaces `newLister`.
- `Reconcile` returns an `exited` row to live when the session file on its tty names the row's own id. One id gives at most one live row.
- `External` lets only a live row hide a session id.

## Why

Three cli tests wrote to the real `sessions.json` (backlog entry 0000135). A row that read `exited` while its session ran then hid that session from `ccl list` and the TUI (backlog entry 0000136).

## Deviations

- Track B's REQ-002 commit also holds track A's REQ-001 files, because both tracks shared one git index.
- A review found that a second reconcile returned an older exited row beside the live one. One rework commit fixed it.

## Validation results

- `gofumpt`, `golangci-lint`, `govulncheck`, and `go test -race ./...` passed, with coverage at 92.1%.
- The real `sessions.json` kept its checksum across the test run.
- On a copy of the real data, the branch binary returned the hidden row. `ccl` 0.36.5 left it `exited`.

## Skipped phases

None.
