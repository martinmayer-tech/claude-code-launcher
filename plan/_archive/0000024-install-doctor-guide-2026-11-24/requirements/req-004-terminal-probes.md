---
title: "Requirement: REQ-004 - Terminal probes"
summary: "ccl probe and the three doctor probes test the Automation grant from a Terminal window, the hub's Bash tool, and a launchd job."
status: "active"
version: "0.12.0"
---
# Requirement: REQ-004 - Terminal probes

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Source:** US-004
**Priority:** must-have

## User Story

As a human, I want the Automation grant tested from each context, so that a missing grant shows before a session fails.

## Functional Requirements
- The hidden `ccl probe terminal --out {file}` lists the Terminal windows. It writes `{"status","detail","fix"}` to the file with mode `0600`. A `terminal.ErrPermission` gives `fail` with the fix `Allow ccl to control Terminal in System Settings > Privacy & Security > Automation`.
- The Terminal window probe opens a window that runs `{exe} probe terminal --out {file}`, waits for the file, and closes the window.
- The hub Bash probe runs `claude -p` in the hub folder, with `--allowedTools` limited to the one probe command, and waits for the file.
- The launchd probe writes a one-off plist with `RunAtLoad`, loads it with `launchctl bootstrap`, waits for the file, then runs `bootout` and deletes the plist.
- The Terminal window probe and the launchd probe wait up to 30 seconds. The hub Bash probe waits up to 120 seconds, because a model runs the command. A timeout gives `fail` with a fix that names the context.
- Probe files live in `{ccl dir}/probe/` with mode `0700` and one random name each. Each probe deletes its file.
- `ccl doctor` registers the three probes as checks. `ccl install` runs the same three.

## Acceptance Criteria
- [ ] AC-1: The probe command
  - Given a fake terminal that lists windows, and then one that returns `ErrPermission`
  - When `ccl probe terminal --out {file}` runs
  - Then the file holds `ok`, and then `fail` with the fix, and its mode is `0600`
- [ ] AC-2: Each context
  - Given fakes for the terminal, the runner, and the clock
  - When each probe runs with a result file that appears, and then one that never appears
  - Then the first reports the file's status and the second reports `fail` after the timeout, and no probe file remains
- [ ] AC-3: The launchd probe cleans up
  - Given a fake runner
  - When the launchd probe runs
  - Then the runner saw `bootstrap` then `bootout`, and the plist is gone

## Dependencies
- none.

## Input Validation

- [ ] Input source: the `--out` path
- [ ] Allowed character pattern: an absolute path inside `{ccl dir}/probe/`
- [ ] maximum length: not applicable
- [ ] Failure behaviour: usage error for any other path or argument
- [ ] Logging policy: the file holds a status and a short detail only
