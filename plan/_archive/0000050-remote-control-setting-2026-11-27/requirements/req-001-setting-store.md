---
title: "Requirement: REQ-001 - Store the setting"
summary: "Each project folder holds an optional remote-control file that defaults to off."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Store the setting

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Source:** US-001
**Priority:** must-have

## User Story

As a ccl user, I want each project to keep a Remote Control setting, so that sessions use it only by choice.

## Functional Requirements
- The `projects` store reads the `remote-control` file in a project folder. The text `on`, with or without a trailing newline, means on.
- A missing file, any other text, or an unreadable file means off.
- The store sets the setting by writing `on` or `off` to the file. It writes through a temporary file and a rename.
- The store finds a project by folder path. It matches the given path or the resolved path.

## Acceptance Criteria
- [ ] AC-1: The default is off
  - Given a project with no `remote-control` file
  - When the store reads the setting
  - Then the setting is off
- [ ] AC-2: Only `on` turns it on
  - Given a `remote-control` file that holds `on`
  - When the store reads the setting
  - Then the setting is on, and any other text gives off
- [ ] AC-3: A set survives a new process
  - Given a project and a new store handle
  - When the caller turns the setting on
  - Then the new handle reads on

## Dependencies
- Step 1 of initiative 0000041 (the `projects` store)
