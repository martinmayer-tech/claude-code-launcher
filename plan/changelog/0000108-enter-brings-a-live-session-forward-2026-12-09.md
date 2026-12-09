# Changelog (0000108-enter-brings-a-live-session-forward, 09 Dec 2026)

**Feature:** Enter brings a live session forward
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `enter` on a running or waiting session in the TUI brings its Terminal window to the front and makes Terminal the active app.
- `enter` on an ended session shows a status line that names `r`.
- `o` keeps opening a new session. `enter` in the projects pane keeps opening one.
- The `terminal` component gains a `Focuser` interface, `focus.applescript`, and a fake.
- The `Backend` interface gains `Focus`, which the `cli` backend implements.

## Why

`enter` on a running session opened one more session. The human had to hunt through Terminal windows to reach a live one.

## Deviations

- The chart asked for `Focus` on the `terminal` interface. The step adds a separate `Focuser` interface beside `Lister` and `Sender`, so no existing fake changes. ADR-0000041 records the choice.

## Validation results

- The suite, lint, vulnerability check, coverage gate (92.2%), and file gates pass.
- The script compiles and exits with error -1719 for a missing window.
- Raising a real window is not-verifiable in an unattended run.

## Skipped phases

None.
