---
title: "Requirement: REQ-002 - Set the setting by command"
summary: "ccl project set turns the setting on or off for one project."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Set the setting by command

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Source:** US-002
**Priority:** must-have

## User Story

As a ccl user, I run `ccl project set {name} remote-control on` or `off`, so that I change the setting for one project.

## Functional Requirements
- `ccl project set {name} remote-control on` writes `on`. The value `off` writes `off`.
- An unknown project fails and names `ccl project list`.
- A key other than `remote-control`, or a value other than `on` or `off`, fails with a usage error and writes nothing.
- The command prints the project name and the new setting.

## Acceptance Criteria
- [ ] AC-1: The command turns the setting on
  - Given a project named `app`
  - When `ccl project set app remote-control on` runs
  - Then the project's `remote-control` file holds `on`
- [ ] AC-2: A bad value fails
  - Given a project named `app`
  - When `ccl project set app remote-control maybe` runs
  - Then the command fails and the file keeps its text
- [ ] AC-3: An unknown project fails
  - Given no project named `ghost`
  - When `ccl project set ghost remote-control on` runs
  - Then the command fails and names the project

## Dependencies
- REQ-001
