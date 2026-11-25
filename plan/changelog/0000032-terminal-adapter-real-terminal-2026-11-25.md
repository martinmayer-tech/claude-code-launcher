# Changelog (0000032-terminal-adapter-real-terminal, 25 Nov 2026)

**Feature:** Terminal adapter works on real Terminal
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `open.applescript` and `list.applescript` join fields with `character id 9`. Inside a `tell` block, the word `tab` names a class, so the old scripts wrote the word `tab`.
- `list.applescript` reads ids, ttys, and titles in three bulk Apple events. It took under 1 second with 14 windows open. The baseline was 29 seconds with 9 windows.
- `Open` keeps the launcher after an output parse failure or a timeout. It removes the launcher only when osascript failed before a window opened.
- `close.applescript` sends a hangup to the programs on the window's tty before it closes the window. A running program no longer blocks the close.
- The adapter maps AppleScript error -1719 to `ErrWindowNotFound`.
- Each doctor fix names its failure: a denied grant, a timeout, or unreadable output.
- `.gitignore` holds `/ccl`.
- ADR-0000019 and ADR-0000020 record the decisions.

## Why

`ccl install` failed on the MacBook with three `FAIL` lines. CI missed the faults because the fake adapter writes a real tab and never opens a window.

## Deviations

- The real-Terminal run found that a window with a running program ignores `close`. The agent added REQ-006 and ADR-0000020. The design, scope, and plan list them.
- `close.applescript` now fails with `window stayed open` when a confirm sheet blocks the close.
- The contract test's cleanup used a cancelled context and leaked windows. It now uses `context.WithoutCancel`.

## Validation results

- `CCL_E2E=1 go test ./src/terminal` passed on the MacBook on 2026-11-25. No window stayed open.
- `go test -race ./...` passes with 90.4% coverage. Lint, format, and file gates pass.
- The built `ccl probe terminal` returns `ok` in 0.13 seconds. `ccl doctor` needs the new binary installed, so the human runs it.

## Skipped phases

None.
