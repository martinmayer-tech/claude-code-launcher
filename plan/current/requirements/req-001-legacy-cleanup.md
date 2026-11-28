---
title: "Requirement: REQ-001 - Clean up an old hub install"
summary: "ccl install and ccl uninstall boot out the old supervisor job and delete the hub files."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Clean up an old hub install

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I run `ccl install` or `ccl uninstall` and the old supervisor job and hub files go, so that nothing reopens a hub.

## Functional Requirements
- `Install` and `Uninstall` run `launchctl bootout gui/{uid}/com.ccl.hub-supervisor` and ignore its failure.
- They delete `~/Library/LaunchAgents/com.ccl.hub-supervisor.plist`.
- They delete `{data}/hub`, `{data}/hub-health.json`, and `{data}/logs/hub-supervisor.log`. A missing path raises no error. Any other error fails the command.
- `Install` writes no hub folder and loads no launch agent.
- `uninstall --keep-data` still removes the job and the plist and leaves the rest of the data folder.

## Acceptance Criteria
- [ ] AC-1: Old hub removed at install
  - Given a data folder with `hub/`, `hub-health.json`, `logs/hub-supervisor.log`, and an old plist
  - When `Install` runs with a fake runner
  - Then the runner receives the `bootout` call and none of the four paths exists
- [ ] AC-2: Clean Mac
  - Given a data folder with none of the hub paths
  - When `Install` runs
  - Then it succeeds
- [ ] AC-3: A removal error fails
  - Given a hub path that cannot be deleted
  - When `Install` runs
  - Then it returns the error

## Dependencies
- Step 4 of initiative 0000041 (the TUI replaces the hub's local role)
