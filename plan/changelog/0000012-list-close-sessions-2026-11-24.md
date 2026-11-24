# Changelog (0000012-list-close-sessions, 24 Nov 2026)

**Feature:** List and close sessions
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl list [--json]` reconciles the registry against the live windows and processes, and prints each session with its status.
- `ccl close {name}` checks the tty, types `/exit`, sends `SIGTERM` after 15 seconds, closes the window, and marks the entry `exited`. The entry keeps its session id for resume.
- `ccl close --all` closes every session except the hub and any entry that already reads `exited`. It reports each result and exits 1 if any close failed.
- The `terminal` component gains `List` and `Send`, with two fixed AppleScript files. `Close` removes a launcher by the title uuid.
- The `sessions` component gains the `Closer`, the `ps` reader, the session-id match, and the window-list adapter.
- ADR-0000011 records the tty check and the close timeline.

## Why

The human needs to see the open sessions and close one or all of them without losing work. Step 8 reuses the close path for snapshot and restore.

## Deviations

- A `claude` process that names the session wins over other processes on the tty. Child processes such as MCP servers then never refuse a close. The plan said that any non-shell process refuses.
- The agent ran the TDD loop in one session and dispatched no subagent.

## Validation results

- `gofumpt`, `golangci-lint`, `go test -race` (92.0% total coverage), and the file gates pass. `govulncheck` is absent locally and runs in CI.
- A clean clone of `HEAD` runs the pack suite with 58 failing suites. The base commit fails the same 58 suites, so the run adds none.
- The security review found 6 findings, none critical or high.
- Execution verification confirmed 17 criteria. Two are not-verifiable. A real `ccl close` run needs a login and an Automation grant, and the human records it. The macOS CI job needs the PR run.

## Skipped phases

None.
