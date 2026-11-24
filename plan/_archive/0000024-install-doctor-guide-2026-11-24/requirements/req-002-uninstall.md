---
title: "Requirement: REQ-002 - Uninstall"
summary: "ccl uninstall removes the agent, the binary, and the data folder."
status: "active"
version: "0.12.0"
---
# Requirement: REQ-002 - Uninstall

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Source:** US-002
**Priority:** must-have

## User Story

As a human, I want one command to remove everything ccl added, so that nothing stays behind.

## Functional Requirements
- `ccl uninstall` removes the supervisor agent through `hub.Agent.Remove`, the binary at the fixed path, and the data folder.
- Uninstall then removes each empty folder up to the home folder, starting at `{home}/.local/bin` and `{home}/Library/LaunchAgents`.
- Uninstall refuses while an update or restart job is open, and names the job.
- `--keep-data` leaves the data folder and its files.
- Uninstall succeeds when it finds nothing to remove. It reports what it removed.
- Any other argument exits 2 with the usage line.

## Acceptance Criteria
- [ ] AC-1: No file left
  - Given a temporary HOME that holds only the result of `Install`
  - When `Uninstall` runs
  - Then the HOME holds no file
- [ ] AC-2: Keep the data
  - Given an installed HOME and `--keep-data`
  - When `Uninstall` runs
  - Then the registry file remains and the binary and the agent plist are gone
- [ ] AC-3: Open job and empty install
  - Given an open job, and then a HOME with nothing installed
  - When `Uninstall` runs
  - Then the first refuses and removes nothing, and the second exits 0

## Dependencies
- REQ-001.

## Input Validation

- [ ] Input source: the arguments
- [ ] Allowed character pattern: the fixed flag `--keep-data`
- [ ] maximum length: not applicable
- [ ] Failure behaviour: usage error
- [ ] Logging policy: the output lists removed paths and holds no secret
