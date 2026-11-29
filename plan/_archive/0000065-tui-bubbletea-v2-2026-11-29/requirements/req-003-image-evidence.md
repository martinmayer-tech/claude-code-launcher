---
title: "Requirement: REQ-003 - Image evidence"
summary: "Each TUI state has a before and an after image in the run archive and the PR."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Image evidence

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000065-tui-bubbletea-v2
**Source:** US-003
**Priority:** should-have

## User Story

As a reviewer, I compare images of each TUI state before and after the change, so that I check the layout.

## Functional Requirements
- The step captures each TUI state at 100 by 30 cells before the port and after it.
- `freeze` renders each capture to a PNG file in `screenshots/` of the run archive.
- The PR body links each image.

## Acceptance Criteria
- [ ] AC-1: Paired images
  - Given the run archive
  - When a reviewer lists `screenshots/`
  - Then each TUI state has one before image and one after image

## Dependencies
- REQ-002
