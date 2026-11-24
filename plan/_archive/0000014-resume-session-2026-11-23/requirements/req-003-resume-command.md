---
title: "Requirement: REQ-003 - Resume command"
summary: "ccl resume reopens one past session in a Terminal window with Remote Control on."
status: "active"
version: "0.4.0"
---
# Requirement: REQ-003 - Resume command

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I run `ccl resume {repo} {id}`, so that the session reopens with Remote Control on.

## Functional Requirements
- `{id}` is a full session id or a prefix of one. A prefix that matches more than one session fails and names the candidates.
- A session id must match `^[A-Za-z0-9-]{1,64}$` before it reaches any argument.
- `Resume` opens a window through `Terminal.Open` in the repo folder and runs `claude --resume {id} --name {n} --remote-control {n}`.
- `{n}` is the `--name` flag, or the base name of the repo folder.
- On success `Resume` adds a registry entry with the name, repo path, session id, window id, tty, and status `running`.
- If an entry of that name exists and its session is not open, `Resume` updates it. If the session is open, REQ-004 applies.
- The command prints the name, the session id, and the window id. With `--json` it prints them as one object.

## Input Validation

- [x] Input source: the repo, the id, and the `--name` flag
- [x] Allowed character pattern: the id pattern above. The name follows the terminal adapter rules.
- [x] maximum length: 64 characters for the id and 255 for the name
- [x] Failure behaviour: return a usage error with exit 2 for a bad id, a missing session, or an ambiguous prefix
- [x] Logging policy: the command prints no prompt text

## Acceptance Criteria
- [ ] AC-1: Launcher argv
  - Given a fake terminal and a transcript for session `abc-123` in repo `api`
  - When the operator resumes `abc`
  - Then the terminal receives `claude`, `--resume`, `abc-123`, `--name`, `api`, `--remote-control`, `api` in order
- [ ] AC-2: Registry entry
  - Given a successful resume
  - When the command ends
  - Then the registry holds an entry `api` with the session id, window id, and status `running`
- [ ] AC-3: Ambiguous and bad ids
  - Given two sessions whose ids share a prefix and an id with a space
  - When the operator resumes the shared prefix and the bad id
  - Then both fail with exit 2 and the first error names both candidates

## Dependencies
- REQ-001
- REQ-002
