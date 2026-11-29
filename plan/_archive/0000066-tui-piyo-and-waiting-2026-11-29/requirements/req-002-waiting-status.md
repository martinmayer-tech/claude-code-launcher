---
title: "Requirement: REQ-002 - Waiting status and faces"
summary: "The registry reports a waiting session, and the TUI shows sleepy Mochi for it and a new face for an exited session."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Waiting status and faces

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000066-tui-piyo-and-waiting
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I see sleepy Mochi on a session that waits for my input, so that I know which window needs me.

## Functional Requirements
- The registry adds status `waiting`. A `running` verdict becomes `waiting` when the Claude Code file at `~/.claude/sessions/{pid}.json` with the entry's `sessionId` reports `status: "waiting"`.
- A missing file, an unreadable file, or another status leaves `running`.
- The registry reads only `sessionId` and `status`, and writes no Claude Code file.
- The TUI shows sleepy Mochi for `waiting` and a new static face `(-_-)` for `exited`.
- `sessions.json` keeps schema version 1. An old file loads as before.

## Acceptance Criteria
- [ ] AC-1: Waiting verdict
  - Given a running session and a reader that reports `waiting` for its session id
  - When `Reconcile` runs
  - Then the entry status is `waiting`
- [ ] AC-2: Fallback to running
  - Given a running session and a reader that has no file or fails
  - When `Reconcile` runs
  - Then the entry status is `running`
- [ ] AC-3: Faces
  - Given sessions with status `waiting` and `exited`
  - When a test draws the screen
  - Then `waiting` shows sleepy Mochi and `exited` shows `(-_-)`

## Dependencies
- none
