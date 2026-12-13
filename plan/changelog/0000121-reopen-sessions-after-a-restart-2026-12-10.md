# Changelog (0000121-reopen-sessions-after-a-restart, 2026-12-10)

**Feature:** Reopen sessions after a restart
**Version:** set by the merge queue at merge
**PR:** 96

## What changed

- `ccl` marks each session that a crash or reboot ended, in a new `endedAtRestart` field of `sessions.json`.
- The TUI status line names the count at the first load. `R` reopens those sessions.
- `ccl restore` reopens them when no snapshot job waits. `ccl list` shows `exited (restart)`.
- `registry` gains `WithBootTime` and `BootTimeSource`. `lifecycle` gains `Job.Exclusive`.

## Why

An unplanned restart takes no snapshot, so the human had to reopen each session by hand.

## Deviations

- Resume now skips the tty check of an exited entry, because a reboot reuses tty names.
- Closing a session, or resuming it under another name, clears its mark.
- One marked session reads in the singular on the status line.

## Validation results

- Format, lint, race, coverage (92.3%), file gates, and a clean-clone `go test ./...` pass.
- `govulncheck` passes on Go 1.27.5, which the initiative branch pins after GO-2026-7038.
- A built `ccl` marked the older entries and named them in the TUI.

## Skipped phases

None.
