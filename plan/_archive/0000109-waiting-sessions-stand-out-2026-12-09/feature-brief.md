---
title: "Feature Brief - Waiting sessions stand out"
summary: "A waiting session shows a marker on its project row, a total in the footer, and a macOS notification, and ccl notify turns the notification off."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Waiting sessions stand out

**Feature ID:** 0000109-waiting-sessions-stand-out

## Business Goal

A session that waits for the human shows only a badge colour and a character pose in the right pane. A project row shows nothing, and a TUI behind other windows tells the human nothing. After this change, the project row and the footer show the waiting sessions, and a notification reaches the human outside the TUI.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Waiting marker and count | As a `ccl` user, I see a marker and a count on a project row with a waiting session, and a total in the footer | must-have | 1 |
| Waiting notification | As a `ccl` user, I get one macOS notification when a session changes to `waiting` | must-have | 1 |
| Notify setting | As a `ccl` user, I run `ccl notify on` or `ccl notify off` to turn the notification on or off | must-have | 1 |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| projects | component-pack | existing | Owns the `notify` file, next to the `motion` file |
| tui | component-pack | existing | Draws the marker, the count, and the footer total. Detects a change to `waiting` and calls the backend |
| cli | component-pack | existing | Adds `ccl notify`, and implements the backend notify calls with `/usr/bin/osascript` |

### Data Ownership

The `projects` component owns the `notify` file. No other component writes it.

## Scope Boundaries

### In Scope

- A project row with a waiting session shows a marker and the count of waiting sessions.
- The footer shows `{n} waiting` when the total is above 0.
- One notification per change to `waiting`, naming the session and its project. The first load sends none, and a session that stays `waiting` sends no second one.
- The `cli` backend sends it with `/usr/bin/osascript` and `display notification`, with the title and text as `on run argv` arguments.
- `ccl notify`, `ccl notify on`, and `ccl notify off`, with a help page, as `ccl motion` has.
- Tests and docs for `projects`, `tui`, and `cli`.

### Out of Scope

- A sound, a badge on the Dock icon, or a click action on the notification.
- A notification for any status other than `waiting`.
- Sessions that `ccl` did not open (step 4 of the initiative).

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] A test moves a fake session from `running` to `waiting`. The fake backend receives one notification, and a second refresh sends none.
- [ ] With the `notify` file set to `off`, the same move sends no notification.

## Source

Backlog entry 0000104, filed 2026-12-09. Initiative 0000102, step 2.
