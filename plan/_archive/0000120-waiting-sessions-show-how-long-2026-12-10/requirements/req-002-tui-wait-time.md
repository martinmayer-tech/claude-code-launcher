---
title: "Requirement: REQ-002 - TUI wait time"
summary: "As the human, I see how long each waiting session has waited, so that I answer the oldest first."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - TUI wait time

**Feature:** 0000120-waiting-sessions-show-how-long
**Source:** US-001
**Priority:** must-have

## User Story

As the human, I see how long each waiting session has waited, so that I answer the oldest first.

## Functional Requirements

- `tui.Session` gains `WaitingSince`.
- `tui.WaitText(since, now)` returns `waiting <1m`, then whole minutes, hours, and days, rounded down. A zero start returns `waiting`.
- The waiting badge of a row shows that text. Each refresh tick draws it again.

## Acceptance Criteria

- [ ] AC-1: the row shows the minutes
  - Given a fixed clock and a session that started to wait 12 minutes earlier
  - When the TUI draws
  - Then the row reads `waiting 12m`
- [ ] AC-2: the text has each unit
  - Given waits of 59 seconds, 1 minute, 1 hour, 1 day, and a start in the future
  - When `WaitText` runs
  - Then it returns `<1m`, `1m`, `1h`, `1d`, and `<1m` after `waiting`
