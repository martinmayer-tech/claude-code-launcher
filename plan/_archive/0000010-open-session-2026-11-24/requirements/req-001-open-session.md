---
title: "Requirement: REQ-001 - Open a session"
summary: "ccl open starts Claude Code with Remote Control in a window, after it checks the repo folder."
status: "active"
version: "0.6.0"
---
# Requirement: REQ-001 - Open a session

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000010-open-session
**Source:** US-001
**Priority:** must-have

## User Story

As a phone user, I run `ccl open {repo}`, so that a visible window runs Claude Code with Remote Control on.

## Functional Requirements
- `ccl open {repo} [--name {n}]` takes one positional argument and an optional name.
- An argument with a `/` or a leading `~` or `.` names a folder. Any other argument resolves through `repos.Resolve` over the configured roots.
- `sessions.Opener.Open` fails with `ErrNotGitRepo` unless the folder exists and holds `.git` as a folder or a file. No window opens in that case.
- `Open` generates a UUID with `terminal.NewUUID` and calls `Terminal.Open` with the command `claude` and the arguments `--session-id {uuid} --name {name} --remote-control {name}`, in the repo folder.
- The result holds the name, session id, window id, and `awaitsTrust: true`. The human text says that the session awaits folder trust.
- A bad usage exits 2. A failed check or open exits 1.

## Acceptance Criteria
- [ ] AC-1: Argv reaches the launcher
  - Given a git folder and a fake terminal
  - When the operator runs `ccl open {folder} --json`
  - Then the launcher script holds the exact `claude --session-id {uuid} --name {name} --remote-control {name}` argv and the output holds the name, session id, and window id
- [ ] AC-2: No git folder, no window
  - Given a folder with no `.git`
  - When the operator runs `ccl open {folder}`
  - Then the exit code is 1 and the fake terminal holds no window
- [ ] AC-3: Short name resolves
  - Given a root that holds the repo `catalogue`
  - When the operator runs `ccl open cat`
  - Then the window opens in the `catalogue` folder, and an ambiguous name exits 1 and names the candidates

## Dependencies
- Steps 2, 3, and 4: `terminal`, `registry`, and `repos`.

## Input Validation

- [ ] Input source: the command-line argument
- [ ] Allowed character pattern: a short name matches `^[A-Za-z0-9._-]+$`, and a path must exist as a folder
- [ ] maximum length: 255 characters for a short name
- [ ] Failure behaviour: exit 2 for a name outside the rule, exit 1 for a missing folder
- [ ] Logging policy: the error text repeats the rejected value once, quoted
