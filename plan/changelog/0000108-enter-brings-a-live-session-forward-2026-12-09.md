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
