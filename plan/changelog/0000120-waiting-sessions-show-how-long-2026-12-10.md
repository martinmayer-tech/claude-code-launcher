# Changelog (0000120-waiting-sessions-show-how-long, 2026-12-10)

**Feature:** Waiting sessions show how long
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- A waiting row in the TUI shows how long the session has waited, such as `waiting 12m`.
- `ccl list` shows the same text, and `ccl list --json` adds `waitingSince` on waiting sessions.
- A session that `ccl` did not open shows its wait too, from `statusUpdatedAt` in its Claude Code session file.
- `registry.External` gains `StatusUpdatedAt`. The `tui` package gains `Session.WaitingSince`, `WaitText`, and `WithClock`.

## Why

With several waiting sessions, the human could not tell which one had waited longest.

## Deviations

- The registry also drops a `statusUpdatedAt` past the year 9999, which JSON cannot hold.

## Validation results

- Format, lint, vulnerability, race, coverage (92.2%), and file gates pass. A clean-clone `go test ./...` passes.
- A built `ccl` showed `waiting 3h` for an external session, in the list and the TUI.

## Skipped phases

None.
