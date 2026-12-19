---
title: "Requirement: REQ-001 - Exited row skips the tty lookup"
summary: "An exited row finds its window by window id and title, never by tty."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Exited row skips the tty lookup

**Feature:** 0000132-close-skips-a-reused-tty
**Source:** US-001
**Priority:** must-have

## User Story

As a developer, I run `ccl close` on an exited row, so that no unrelated shell window closes.

## Functional Requirements
- For an entry that reads `exited`, `findWindow` does not match a window by tty.
- For an entry that reads `exited`, `findWindow` matches a window whose id equals the entry window id and whose title starts with `ccl:{name}:`.
- For an entry that does not read `exited`, `findWindow` matches by tty first, as before.
- `PruneLaunchers` uses `findWindow`. It no longer treats a window that holds only the old tty as the window of an exited entry.

## Acceptance Criteria
- [ ] AC-1: reused tty
  - Given an exited row and a shell window that holds the old tty of the row
  - When the developer runs `ccl close` on the row
  - Then the shell window stays open and the row reads `exited`
- [ ] AC-2: matching window
  - Given an exited row and a window with the row window id and a `ccl:{name}:` title
  - When the developer runs `ccl close` on the row
  - Then that window closes
- [ ] AC-3: running row
  - Given a running row and a window that holds its tty
  - When the developer runs `ccl close` on the row
  - Then the window closes as before

## Dependencies
- none
