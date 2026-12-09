---
title: "Requirement: REQ-002 - backend focus"
summary: "The Backend interface gains Focus, and the cli backend runs it over the registry and the terminal."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - backend focus

**Feature:** 0000108-enter-brings-a-live-session-forward
**Source:** US-001
**Priority:** must-have

## User Story

As a `ccl` user, I want the TUI to ask for a window by session name, so that the TUI runs no process itself.

## Functional Requirements

- `Backend` gains `Focus(name string) (string, error)`.
- The `cli` backend reads the registry entry by name and refuses an entry with no window id.
- It then calls `terminal.Focuser.Focus` with that window and returns `Brought session {name} to the front.`
- An unknown name returns an error that wraps `registry.ErrNotFound`.
- The `tui` component runs no process.

## Acceptance Criteria

- [ ] AC-1: focus calls the terminal with the entry window
  - Given a registry entry named `a` with window id `7` and a fake terminal that holds window `7`
  - When `Focus("a")` runs
  - Then the fake records window `7` and the result names `a`
- [ ] AC-2: an unknown session returns an error
  - Given an empty registry
  - When `Focus("a")` runs
  - Then the error wraps `registry.ErrNotFound` and the terminal gets no call
- [ ] AC-3: an entry with no window id returns an error
  - Given an entry with an empty window id
  - When `Focus` runs
  - Then the error names the session and the terminal gets no call

## Input Validation

- [ ] Input source: the session name from the TUI row
- [ ] Allowed pattern: any name that the registry holds
- [ ] Failure behaviour: an error string for the status line
