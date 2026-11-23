---
title: "Requirement: REQ-001 - Durable store"
summary: "The registry saves session entries to a private, versioned JSON file and loads them back."
status: "active"
version: "0.2.0"
---
# Requirement: REQ-001 - Durable store

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Source:** US-001
**Priority:** must-have

## User Story

As the `ccl` program, I save every session entry to `sessions.json`, so that a crash or reboot loses nothing.

## Functional Requirements
- The file lives at `~/Library/Application Support/ccl/sessions.json`. A caller can pass another folder.
- The file holds `schemaVersion` (the number 1) and a `sessions` array.
- The folder has mode `0700` and the file has mode `0600`.
- A missing folder or file loads as an empty registry. The first save creates both.
- A file with another `schemaVersion`, or with invalid JSON, fails to load with an error. The registry never rewrites such a file.

## Acceptance Criteria
- [ ] AC-1: Round trip
  - Given a registry with two entries
  - When the registry saves and a new registry loads the folder
  - Then both entries return with every field equal
- [ ] AC-2: Private modes
  - Given a missing folder
  - When the first save runs
  - Then the folder mode is `0700` and the file mode is `0600`
- [ ] AC-3: Unknown schema
  - Given a file with `schemaVersion` 2
  - When the registry loads it or saves over it
  - Then the call fails with an error and the file bytes stay unchanged

## Dependencies
- none
