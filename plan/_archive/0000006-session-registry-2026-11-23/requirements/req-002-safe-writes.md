---
title: "Requirement: REQ-002 - Safe writes"
summary: "Every write goes through a temp file and a lock, so a crash keeps the old file and two writers lose no entry."
status: "active"
version: "0.2.0"
---
# Requirement: REQ-002 - Safe writes

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Source:** US-002
**Priority:** must-have

## User Story

As the `ccl` program, I write through a temp file and a lock, so that a crash keeps the old file.

## Functional Requirements
- Each save writes a temp file in the same folder. The registry opens it with `O_EXCL` and mode `0600`.
- The registry calls `fsync` on the temp file, renames it over `sessions.json`, and then syncs the folder.
- Each change runs under an exclusive `flock` lock on a separate `sessions.lock` file. The change reads, edits, and writes while it holds the lock.
- A failed save removes its temp file.

## Acceptance Criteria
- [ ] AC-1: Crash keeps the old file
  - Given a saved registry and a fault injected before the rename
  - When a second save runs and fails
  - Then `sessions.json` still holds the first content and no temp file remains
- [ ] AC-2: Concurrent writers
  - Given 20 goroutines that each hold their own registry handle on one folder
  - When each adds a distinct entry at the same time
  - Then a final load holds all 20 entries

## Dependencies
- REQ-001
