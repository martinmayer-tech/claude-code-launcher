# Changelog (0000066-tui-piyo-and-waiting, 29 Nov 2026)

**Feature:** Piyo and a waiting state in the TUI
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- Key `u` in the TUI runs `ccl update` after a confirmation in the status line. `Backend` gains `Update` and `UpdateStatus`.
- Piyo the chick leads the status line. The egg `( ◯ )` rocks while the job runs, and the chick `( •ө• )` shows for 4 animation ticks after it ends.
- The registry adds the status `waiting`. It reads `status` from `~/.claude/sessions/{pid}.json`, which Claude Code writes, and matches each file to an entry by `sessionId`. Any failure leaves `running`.
- Sleepy Mochi marks a `waiting` session. An `exited` session shows the still face `(-_-)`.
- A snapshot keeps a `waiting` session through `Status.Live()`.
- The footer label for the tab key reads `switch`.
- ADR-0000035 records the waiting status. The migration proposal `proposed-waiting-status.md` follows the chart row for step 3.

Breaking: none for a user. `ccl list --json` can now report the status `waiting`.

## Why

Backlog entry 0000061 asked for the update key, Piyo, and a waiting status. Step 7 of the earlier TUI work deferred them.

## Deviations

- The chart row "Claude Code reports no waiting state" does not apply. Claude Code 2.1.332 reports `waiting` in its session files, so the step ships the waiting state and closes entry 0000061.
- `Open` sets the default session-state reader, as the design says. A caller turns it off with `WithSessionStates(nil)`.
- Five existing assertions moved from `exited` to `waiting` for sleepy Mochi.

## Validation results

- `go vet`, `golangci-lint`, `govulncheck`, and `go test -race ./...` pass. A clean clone passes. Coverage is 91.3%.
- A pseudo terminal run shows the confirmation, the footer entry, and the cancel.
- 15 PNG images show the TUI states, rendered by `freeze` v0.2.2.
- A real `waiting` session was not verifiable in this run.

## Skipped phases

None.
