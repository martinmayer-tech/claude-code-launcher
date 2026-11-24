---
title: "Requirement: REQ-004 - Hub resume and update status"
summary: "A stopped hub resumes its own session, and the start reports the update status."
status: "active"
version: "0.6.0"
---
# Requirement: REQ-004 - Hub resume and update status

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000020-hub-session
**Source:** US-004
**Priority:** should-have

## User Story

As a phone user, I restart the hub, so that it resumes its own session.

## Functional Requirements
- If the hub entry exists and its tty runs no `claude`, `Start` opens a window that runs `claude --resume {session id} --name hub --remote-control Launcher`.
- `Start` then updates the entry with the new window id and tty and status `running`. It keeps the session id and the hub flag.
- `Start` reads `update-status.json` from the ccl folder. A missing file gives no status.
- `Start` removes control characters other than newline from the text and cuts it at 4096 bytes. The result and the human output hold it.

## Acceptance Criteria
- [ ] AC-1: Resume argv
  - Given a hub entry with a session id and a tty that runs no `claude`
  - When `Start` runs
  - Then the launcher holds `--resume {id}`, the entry holds the new window, and the result reports `resumed`
- [ ] AC-2: Status text
  - Given an `update-status.json` that holds text with a control character
  - When `Start` runs
  - Then the result holds the text without the control character, cut at 4096 bytes
- [ ] AC-3: Missing status
  - Given no `update-status.json`
  - When `Start` runs
  - Then the result holds an empty status and `Start` succeeds

## Dependencies
- REQ-002 and REQ-003.

## Input Validation

- [ ] Input source: the update status file
- [ ] Allowed character pattern: any text, with control characters removed
- [ ] maximum length: 4096 bytes
- [ ] Failure behaviour: a missing file gives no status, and any other read error returns it
- [ ] Logging policy: none
