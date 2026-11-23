---
title: "Requirement: REQ-004 - Registry API"
summary: "One Go API adds, updates, removes, and lists entries, so no other component touches the file."
status: "active"
version: "0.2.0"
---
# Requirement: REQ-004 - Registry API

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Source:** US-004
**Priority:** must-have

## User Story

As a step author, I call one Go API, so that no other component touches the file.

## Functional Requirements
- An entry holds `name`, `repoPath`, `sessionId`, `windowId`, `tty`, `status`, `hub`, `createdAt`, and `updatedAt`.
- `Add` rejects an empty or duplicate name. It sets `createdAt` and `updatedAt` from an injected clock.
- `Update` changes one entry by name through a function, sets `updatedAt`, and fails if the name does not exist.
- `Remove` deletes one entry by name and fails if the name does not exist.
- `List` returns the entries sorted by name.
- Each change reads the file again under the lock, so a handle never writes a stale copy.

## Acceptance Criteria
- [ ] AC-1: Add and list
  - Given an empty registry
  - When a caller adds two entries
  - Then `List` returns both, sorted by name, with timestamps set
- [ ] AC-2: Duplicate and missing names
  - Given one entry named `a`
  - When a caller adds `a` again, or updates or removes `b`
  - Then each call fails and the file stays the same
- [ ] AC-3: Update and remove
  - Given one entry named `a`
  - When a caller updates its status and then removes it
  - Then the update shows in `List` and the removal leaves an empty list

## Dependencies
- REQ-001
- REQ-002
