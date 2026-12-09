---
title: "Feature Brief - Enter brings a live session forward"
summary: "Enter on a running or waiting session in the TUI brings its Terminal window to the front instead of opening another session."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Enter brings a live session forward

**Feature ID:** 0000108-enter-brings-a-live-session-forward

## Business Goal

In the TUI, `enter` on a running session in the sessions pane opens one more session. To reach a live session, the human hunts through Terminal windows. After this change, `enter` on a live session brings its window to the front in one key press.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Focus a window | As a `ccl` user, I press `enter` on a running or waiting session, so that its Terminal window comes to the front | must-have | 1 |
| Explain an ended session | As a `ccl` user, I press `enter` on an ended session, so that the status line tells me to press `r` to resume | must-have | 1 |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| terminal | component-pack | existing | Gains `Focus` on its `Terminal` interface, a fixed `focus.applescript`, and the fake |
| tui | component-pack | existing | Splits `enter` from `o` in the sessions pane and calls `Backend.Focus` |
| cli | component-pack | existing | Implements `Backend.Focus` over the registry and the terminal |

### Data Ownership

The registry owns `sessions.json`. This step only reads it.

## Scope Boundaries

### In Scope

- `enter` on a `running` or `waiting` session brings its window to the front and makes Terminal the active app.
- `enter` on any other session shows a status line that names `r`.
- `Focus(ctx, Window)` on the `terminal` interface and its fake, backed by a fixed AppleScript file.
- `Backend.Focus` in the `tui` interface, implemented by the `cli` backend.
- Tests and docs for `terminal`, `tui`, and `cli`.

### Out of Scope

- A click on a session row. It selects the row, as now.
- Any change to `o`. It opens a new session in both panes.
- Any change to `enter` in the projects pane.
- Sessions that `ccl` did not open (step 4 of the initiative).

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] A test presses `enter` on a running session with a fake terminal. `Focus` receives the entry's window id, and nothing opens.
- [ ] A test presses `enter` on an exited session. Nothing opens, nothing comes forward, and the status line names `r`.

## Source

Backlog entry 0000103, filed 2026-12-09. Initiative 0000102, step 1.
