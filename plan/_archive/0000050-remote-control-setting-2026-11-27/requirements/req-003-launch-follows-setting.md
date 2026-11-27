---
title: "Requirement: REQ-003 - Launch follows the setting"
summary: "Open, resume, and restore pass --remote-control only when the project setting is on."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Launch follows the setting

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Source:** US-003
**Priority:** must-have

## User Story

As a ccl user, I want `ccl open` and `ccl resume` to pass `--remote-control` only when the setting is on, so that sessions stay private.

## Functional Requirements
- `ccl open` finds the project for the folder. It passes `--remote-control {name}` only when the setting is on. A folder with no project counts as off.
- `ccl resume` and `ccl restore` follow the project's current setting. They never copy the old session's choice.
- The `--settings` fallback on resume applies only when the setting is on.
- Each registry entry records `remoteControl`. A missing field reads as false.

## Acceptance Criteria
- [ ] AC-1: Off by default
  - Given a project with no `remote-control` file and the fake adapter
  - When `ccl open` runs
  - Then the launch arguments hold no `--remote-control`
- [ ] AC-2: On passes the flag
  - Given the setting is on
  - When `ccl open` runs
  - Then the launch arguments hold `--remote-control`
- [ ] AC-3: Resume follows the current setting
  - Given a session that ran with the flag and a setting now off
  - When `ccl resume` reopens it
  - Then the launch arguments hold no `--remote-control`

## Dependencies
- REQ-001
