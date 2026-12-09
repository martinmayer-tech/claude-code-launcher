# Changelog (0000111-show-sessions-ccl-did-not-open, 09 Dec 2026)

**Feature:** Show sessions ccl did not open
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl list` and the TUI show each live Claude Code session that runs in a project folder and that no registry entry holds. The row name is `external-{pid}` and the row carries the label `external`. `ccl list --json` adds `"external": true`.
- `enter` on an external row brings its Terminal window forward. `ccl` finds the window by the tty of the process.
- `c`, `x`, and `r` on an external row show a refusal in the status line. `ccl close external-{pid}` returns a refusal.
- The `registry` component gains `External()`, which reads `pid`, `sessionId`, `cwd`, and `status` from `~/.claude/sessions/*.json`. The `Backend` interface gains `FocusExternal`, and `Session` gains `External` and `PID`.

## Why

On 2026-12-09, a Claude Code session ran in `~/d/claude-code-launcher`, but `ccl list` showed that project's only entry as `exited`. The registry listed only the sessions that `ccl` opened.

## Deviations

- u2 added `Session.External`, `Session.PID`, and `Backend.FocusExternal` to `src/tui/backend.go`, because `cli` cannot build without them. The plan had them in u3.

## Validation results

- The suite with the race detector, lint, vulnerability check, coverage gate (92.1%), and file gates pass. The clean-clone `go test ./...` passes.
- The built `ccl` binary showed only the session of a project folder as `external`. It held no other field, wrote no `sessions.json`, and refused `ccl close external-{pid}` with exit 1.
- `enter` on a real Terminal window is not-verifiable in an unattended run.

## Skipped phases

None.
