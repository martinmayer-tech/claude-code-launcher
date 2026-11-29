---
title: "Requirement: REQ-003 - Snapshot keeps a waiting session"
summary: "A snapshot closes and restores a session that waits for input."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Snapshot keeps a waiting session

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000066-tui-piyo-and-waiting
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I snapshot my sessions while one waits for input, so that the update or restart reopens it.

## Functional Requirements
- `registry.Status` gains a method `Live()` that is true for `running` and `waiting`.
- The lifecycle snapshot lists every session whose status is live.

## Acceptance Criteria
- [ ] AC-1: Snapshot keeps waiting
  - Given a registry with one `running` and one `waiting` session
  - When the job takes a snapshot
  - Then the job file lists both sessions

## Dependencies
- REQ-002
