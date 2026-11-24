---
title: "Requirement: REQ-002 - Session names"
summary: "A session takes the repo name by default, with a numbered suffix when the name is taken."
status: "active"
version: "0.6.0"
---
# Requirement: REQ-002 - Session names

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000010-open-session
**Source:** US-002
**Priority:** must-have

## User Story

As an operator, I open two sessions in one repo, so that each gets its own name.

## Functional Requirements
- With no `--name`, the name is the base name of the repo folder.
- If a registry entry holds the name, the default name takes the suffix `-2`, then `-3`, and so on, until no entry holds it.
- An explicit `--name` that an entry holds fails with `ErrNameInUse` before any window opens.
- A name must match `^[A-Za-z0-9._-]+$` and hold at most 64 characters. Otherwise `Open` fails with `ErrInvalidName`, and the command exits 2.
- If `Registry.Add` fails with `ErrExists` after the window opens, `Open` closes the window and retries with the next suffix for a default name.

## Acceptance Criteria
- [ ] AC-1: Second session gets a suffix
  - Given the registry holds an entry named `app`
  - When the operator opens the folder `app`
  - Then the new session takes the name `app-2`
- [ ] AC-2: Explicit name collision fails
  - Given the registry holds an entry named `work`
  - When the operator runs `ccl open {repo} --name work`
  - Then the exit code is 1 and no window opens
- [ ] AC-3: Bad name fails
  - Given the name `a/b`
  - When the operator runs `ccl open {repo} --name a/b`
  - Then the exit code is 2 and no window opens

## Dependencies
- REQ-001 for the open flow.

## Input Validation

- [ ] Input source: the `--name` flag, or the repo folder base name
- [ ] Allowed character pattern: `^[A-Za-z0-9._-]+$`
- [ ] maximum length: 64 characters
- [ ] Failure behaviour: return `ErrInvalidName`, and the command exits 2. A folder base name outside the rule also fails, and the error tells the user to pass `--name`.
- [ ] Logging policy: the error text repeats the rejected name once, quoted
