---
title: "Requirement: REQ-002 - Hub start"
summary: "ccl hub start opens the hub in its folder with Remote Control named Launcher and records an entry with the hub flag."
status: "active"
version: "0.6.0"
---
# Requirement: REQ-002 - Hub start

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000020-hub-session
**Source:** US-002
**Priority:** must-have

## User Story

As a phone user, I run `ccl hub start`, so that one hub session opens with Remote Control named Launcher.

## Functional Requirements
- `ccl hub start` takes no other argument. Any other subcommand or argument exits 2 with a usage line.
- With no hub entry, `Start` installs the folder, then opens a window in it. The window runs `claude --session-id {uuid} --name hub --remote-control Launcher`.
- `Start` adds an entry named `hub` with `hub: true`, status `running`, the folder, the session id, the window id, and the tty.
- If `Registry.Add` fails, `Start` closes the window and returns the error.
- An entry named `hub` without the hub flag stops `Start` with `ErrNameInUse` before any window opens.
- The result holds the name, session id, window id, and the flags `resumed` and `alreadyRunning`.

## Acceptance Criteria
- [ ] AC-1: Argv and entry
  - Given a fake terminal and an empty registry
  - When `Start` runs
  - Then the launcher holds the exact argv and the registry holds one running entry with `hub: true`
- [ ] AC-2: Failed write closes the window
  - Given a registry that fails on `Add`
  - When `Start` runs
  - Then the fake terminal holds no open window and `Start` returns the error
- [ ] AC-3: Name clash and usage
  - Given a plain session named `hub`
  - When `Start` runs, or `ccl hub` runs with a bad subcommand
  - Then `Start` returns `ErrNameInUse` and opens no window, and the bad subcommand exits 2

## Dependencies
- REQ-001.

## Input Validation

- [ ] Input source: the command-line subcommand
- [ ] Allowed character pattern: the single word `start`
- [ ] maximum length: not applicable
- [ ] Failure behaviour: exit 2 for any other word
- [ ] Logging policy: the error text repeats the rejected word once, quoted
