---
title: "Requirement: REQ-001 - List sessions"
summary: "ccl list prints every registry entry with its reconciled status."
status: "active"
version: "0.7.0"
---
# Requirement: REQ-001 - List sessions

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000012-list-close-sessions
**Source:** US-001
**Priority:** must-have

## User Story

As an operator, I run `ccl list`, so that I see each session and whether it still runs.

## Functional Requirements
- `ccl list [--json]` takes no argument. An argument exits 2.
- The command reconciles the registry against the live windows and processes, and prints each entry.
- The text form prints one row per entry with the name, status, hub marker, and repo path.
- The JSON form prints `{"sessions":[...]}`. Each item holds `name`, `repoPath`, `sessionId`, `windowId`, `status`, and `hub`.
- A registry with no entries prints an empty list and exits 0.
- If Terminal denies the window list, the statuses read `unknown` and the command still exits 0.

## Acceptance Criteria
- [ ] AC-1: Entries show their status
  - Given two registry entries and a fake terminal that holds one of their windows
  - When the operator runs `ccl list --json`
  - Then the output holds both entries, one `running` and one `window-lost` or `exited`
- [ ] AC-2: Empty registry
  - Given no registry file
  - When the operator runs `ccl list`
  - Then the exit code is 0 and the output holds no session row
- [ ] AC-3: Window list fails
  - Given a terminal whose `List` fails
  - When the operator runs `ccl list`
  - Then every status reads `unknown` and the exit code is 0

## Dependencies
- Step 3 (`registry`) and REQ-004 (`terminal.List`).
