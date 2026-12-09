# Verification report - 0000108-enter-brings-a-live-session-forward

## What ran

- The agent ran `go test ./...` in a clean clone of `HEAD` with `clean-clone-test.mjs`. Every package passed.
- The agent ran the embedded script `focus.applescript` against real Terminal.

## Criteria

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 to AC-3 | Unit tests | verified | `TestReq001Focus*` in `src/terminal/focus_test.go` pass |
| REQ-001 script behaviour | `osacompile`, then `osascript` with window id 999999 | verified | The script compiles. A missing window exits non-zero with error -1719, which `mapError` maps to `ErrWindowNotFound`. A call with no argument fails with its own message. |
| REQ-001 raising a real window | Not run | not-verifiable | Raising a window needs an open Terminal session. The unattended run opens none. The human repeats it with `CCL_E2E=1` or by pressing `enter` in the TUI. |
| REQ-002 AC-1 to AC-3 | Unit tests | verified | `TestReq002BackendFocus*` in `src/cli/tui_focus_test.go` pass |
| REQ-003 AC-1 to AC-3 | Unit tests with the fake backend | verified | `TestReq003*` in `src/tui/focus_test.go` pass |
