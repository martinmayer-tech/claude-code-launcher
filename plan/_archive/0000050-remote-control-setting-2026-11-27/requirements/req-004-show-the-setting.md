---
title: "Requirement: REQ-004 - Show the setting"
summary: "ccl list and ccl project list show whether Remote Control is on."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Show the setting

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Source:** US-004
**Priority:** should-have

## User Story

As a ccl user, I want `ccl list` and `ccl project list` to show the setting, so that I see which sessions accept remote control.

## Functional Requirements
- `ccl list` adds an `RC` column. It reads `on` for a session that ran with the flag and is empty otherwise. The JSON rows hold `remoteControl`.
- `ccl project list` prints the setting after each path. The JSON rows hold `remoteControl`.

## Acceptance Criteria
- [ ] AC-1: The session list shows the flag
  - Given a registry entry with `remoteControl` true
  - When `ccl list` runs
  - Then its row reads `on` in the `RC` column
- [ ] AC-2: The project list shows the setting
  - Given a project with the setting on
  - When `ccl project list --json` runs
  - Then its row holds `"remoteControl": true`

## Dependencies
- REQ-001
- REQ-003
