---
title: "Feature Brief - Clear exited sessions"
summary: "ccl list --prune removes exited sessions, the TUI x key removes one, and ccl list and the TUI first load drop exited sessions older than 7 days."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Clear exited sessions

**Feature ID:** 0000110-clear-exited-sessions

## Business Goal

On 2026-12-09, `ccl list` showed 18 entries and every one read `exited`. No command removes an exited entry, so the list fills with sessions that ended long ago. After this change, the human removes exited entries on request, and old ones drop by themselves.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Prune exited sessions | As a `ccl` user, I run `ccl list --prune` to remove every exited session and see each name removed | must-have | 1 |
| Remove one session in the TUI | As a `ccl` user, I press `x` twice on an exited session to remove it | must-have | 1 |
| Drop old exited sessions | As a `ccl` user, I no longer see an exited session that is more than 7 days old | must-have | 1 |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| sessions | component-pack | existing | Adds the prune of exited entries through `Registry.Remove` |
| registry | component-pack | existing | Keeps ownership of `sessions.json`. Unchanged. |
| tui | component-pack | existing | Adds the `x` key with its confirmation, and a first-load call to the backend |
| cli | component-pack | existing | Adds `ccl list --prune`, the 7-day drop in `ccl list`, and the backend methods |

### Data Ownership

The `registry` component owns `sessions.json`. Other components change it only through `Registry.Remove`.

## Scope Boundaries

### In Scope

- `ccl list --prune` removes every `exited` entry and prints each name it removed.
- `x` in the sessions pane removes the selected `exited` session after a second `x`. On any other status it shows a status line and removes nothing.
- `ccl list` and the first load of the TUI drop each `exited` entry whose `updatedAt` is more than 7 days old. A refresh tick drops nothing.
- A `running`, `waiting`, `window-lost`, or `unknown` entry is never removed.
- Tests and docs for `sessions`, `tui`, and `cli`.

### Out of Scope

- Removing a launcher file. The existing launcher prune stays as it is.
- A setting for the 7-day limit.
- Sessions that `ccl` did not open (step 4 of the initiative).

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] A test registry holds an exited entry 8 days old, an exited entry 1 day old, and a running entry. After `ccl list`, the last two remain. After `ccl list --prune`, only the running entry remains.

## Source

Backlog entry 0000105, filed 2026-12-09. Initiative 0000102, step 3.
