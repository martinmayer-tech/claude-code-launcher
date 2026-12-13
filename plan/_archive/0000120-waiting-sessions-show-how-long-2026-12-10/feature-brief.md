---
title: "Feature Brief - Waiting sessions show how long"
summary: "The business case, scope, and product requirements for the feature."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Waiting sessions show how long

**Feature ID:** 0000120-waiting-sessions-show-how-long

## Business Goal

With several waiting sessions, the human cannot tell which one has waited longest. `ccl` shows the wait time of each waiting session, so the human answers the oldest one first.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Wait time in the TUI | As the human, I see how long each waiting session has waited, so that I answer the oldest first | should-have | 1 |
| Wait time in `ccl list` | As the human, I read the same wait time in `ccl list` and its JSON, so that a script can sort by it | should-have | 1 |
| External sessions | As the human, I see the wait time of a session that `ccl` did not open, so that no waiting session hides its age | should-have | 1 |

## Scope Boundaries

### In Scope

- The wait time on each waiting TUI row and in `ccl list`
- `waitingSince` in `ccl list --json`

### Out of Scope

- Sorting the rows by wait time
- A change to the notification, the footer count, or the project marker
- A new key

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] With a fixed clock, a session that turned `waiting` 12 minutes earlier reads `waiting 12m` in the TUI row and in `ccl list`.
- [ ] An external session file with `statusUpdatedAt` 3 hours before the test clock reads `waiting 3h`.
- [ ] The text is `waiting <1m` below a minute, then whole minutes, hours, and days, rounded down.
- [ ] `ccl list --json` adds `waitingSince` as an RFC 3339 time on a waiting session only.
