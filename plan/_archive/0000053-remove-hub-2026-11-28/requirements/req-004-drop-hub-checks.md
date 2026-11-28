---
title: "Requirement: REQ-004 - Drop the hub checks"
summary: "ccl doctor and ccl install run no hub check or hub probe."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Drop the hub checks

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Source:** US-004
**Priority:** must-have

## User Story

As a launcher user, I run `ccl doctor` and it checks nothing about the hub, so that it reports no failure for a removed part.

## Functional Requirements
- The `automation-hub-bash` check and probe are gone, so `ccl install` runs two probes.
- The `install` check tests only the binary. It no longer needs the launch agent plist.

## Acceptance Criteria
- [ ] AC-1: Doctor lists no hub check
  - Given the registered checks
  - When a test lists their names
  - Then none holds `hub`
- [ ] AC-2: Install check needs only the binary
  - Given a fake home with the binary and no plist
  - When the `install` check runs
  - Then it passes

## Dependencies
- REQ-001
