---
title: "Requirement: REQ-003 - Drop the hub flag"
summary: "Sessions carry no hub flag, and close --all, snapshot, update, and list treat every session alike."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Drop the hub flag

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Source:** US-003
**Priority:** must-have

## User Story

As a launcher user, I see sessions with no hub column. `close --all`, `snapshot`, and `update` treat every session alike, so that no session gets special handling.

## Functional Requirements
- `registry.Entry` has no `Hub` field, and `sessions.json` entries hold no `hub` key after the next write.
- `lifecycle.Session` has no `Hub` field and `Job` has no `IncludeHub`. The reopen runs one pass.
- `CloseAll` skips only an entry that has exited.
- `ccl list` prints no HUB column, and its JSON rows hold no `hub` key.
- A `sessions.json` or `job.json` that holds `"hub": true` loads without error.

## Acceptance Criteria
- [ ] AC-1: Old file loads
  - Given a `sessions.json` with an entry that holds `"hub": true`
  - When the registry loads and saves it
  - Then the load succeeds and the saved entry holds no `hub` key
- [ ] AC-2: CloseAll closes every session
  - Given two running entries
  - When `CloseAll` runs
  - Then both sessions close and the result skips neither as a hub
- [ ] AC-3: Snapshot includes every running session
  - Given two running sessions
  - When the snapshot runs
  - Then the job file lists both

## Dependencies
- Approval of the `sessions.json` and `job.json` migration proposals
