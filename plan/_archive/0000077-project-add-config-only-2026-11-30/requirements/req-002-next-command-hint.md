---
title: "Requirement: REQ-002 - Next-command hint"
summary: "The success line names ccl open as the next command."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Next-command hint

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000077-project-add-config-only
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I read the next command in the success line, so that I know how to start a session.

## Functional Requirements
- The text output reads `Added project {name} ({path}). Run 'ccl open {name}' to start a session.`
- The command exits 0.

## Acceptance Criteria
- [ ] AC-1: Success line
  - Given a trusted folder named `demo`
  - When a test runs `project add` and reads stdout
  - Then stdout holds the exact line from the functional requirement and the exit code is 0

## Dependencies
- REQ-001
