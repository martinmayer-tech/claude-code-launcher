---
title: "Requirement: REQ-002 - Close a session"
summary: "ccl close {name} checks the tty, asks Claude Code to exit, escalates to SIGTERM, and closes the window."
status: "active"
version: "0.7.0"
---
# Requirement: REQ-002 - Close a session

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000012-list-close-sessions
**Source:** US-002
**Priority:** must-have

## User Story

As an operator, I run `ccl close {name}`, so that the session exits cleanly and its window closes.

## Functional Requirements
- `ccl close {name}` takes one registry name. A name that no entry holds exits 1 with `ErrNotFound`. A prefix does not match.
- The close reads the processes on the entry's tty. It refuses with `ErrWrongProcess` if the entry has no tty. It also refuses if no `claude` process names the session id and a non-shell process runs there. Child processes of the named `claude` process do not refuse. It types nothing in those cases.
- If a `claude` process names the session id, the close types `/exit` into the window with `Send`. It then polls every 500 milliseconds until no such process remains.
- If the process remains 15 seconds after `/exit`, the close sends `SIGTERM` to each matching pid. It then polls for up to 10 more seconds.
- If a process remains after that, the close fails with `ErrStillRunning`, leaves the window open, and leaves the entry `running`.
- If only shells remain on the tty, the close skips `/exit` and signals nothing.
- After the process ends, the close closes the window and marks the entry `exited`. The entry keeps its session id, repo path, and name.
- A window that no longer exists does not fail the close.
- A clock that the caller injects drives every wait and poll.

## Acceptance Criteria
- [ ] AC-1: Exit succeeds
  - Given a running session whose process ends after `/exit`
  - When the close runs
  - Then the fake terminal records `/exit` once, the window closes, and the entry reads `exited` with its session id
- [ ] AC-2: Session needs SIGTERM
  - Given a running session that ignores `/exit`
  - When the close runs with an injected clock
  - Then no signal goes out before 15 seconds, then each matching pid gets `SIGTERM`, and the window closes after the process ends
- [ ] AC-3: Wrong process refuses
  - Given a tty that runs `claude` with another session id, or a non-shell program
  - When the close runs
  - Then it returns `ErrWrongProcess`, the fake terminal records no text, and no signal goes out

## Dependencies
- REQ-004 (`terminal.List` and `terminal.Send`) and step 3 (`registry`).

## Input Validation

- [ ] Input source: the command-line argument and the `ps` output
- [ ] Allowed character pattern: a name is any registry name, and a pid is a whole number above 1
- [ ] maximum length: 64 characters for a name
- [ ] Failure behaviour: exit 2 for a missing name, exit 1 for any refusal
- [ ] Logging policy: the error text repeats the name once, quoted
