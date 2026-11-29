---
title: "Requirement: REQ-002 - Same TUI layout"
summary: "The TUI keeps its layout, keys, and test assertions after the port."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Same TUI layout

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000065-tui-bubbletea-v2
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I see the same layout in the TUI after the upgrade, so that nothing changes by surprise.

## Functional Requirements
- The model, keys, views, and characters keep their behaviour on the v2 API.
- Every assertion in the existing model and character tests stays. The port changes API calls only.
- The `Backend` interface and `tui.Run` keep their signatures.

## Acceptance Criteria
- [ ] AC-1: Tests pass on v2
  - Given the ported model tests
  - When `go test -race ./src/tui/...` runs
  - Then every test passes with no assertion removed
- [ ] AC-2: Same frames
  - Given a fixed terminal size of 100 by 30 cells
  - When the test renders each TUI state
  - Then the frame text matches the frame text from before the port

## Dependencies
- REQ-001
