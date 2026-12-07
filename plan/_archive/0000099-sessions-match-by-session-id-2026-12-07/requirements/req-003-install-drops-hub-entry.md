---
title: "Requirement: REQ-003 - install drops the hub entry"
summary: "ccl install removes the registry entry for the old hub folder through the registry API."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - install drops the hub entry

**Feature:** 0000099-sessions-match-by-session-id
**Source:** US-002
**Priority:** must-have

## User Story

As a `ccl` user, I run `ccl install`, so that the old `hub` entry leaves the list.

## Functional Requirements

- `Installer` has an optional `Registry` field.
- If the installer has a `Registry`, `Install` calls `RemoveByRepoPath` for `{DataDir}/hub`, after the legacy cleanup.
- `defaultInstaller` in `cli` sets `Registry` to a handle on the data folder.
- `install` never writes `sessions.json` itself.

## Acceptance Criteria

- [ ] AC-1: install drops the hub entry
  - Given a registry with an entry whose repo path is `{DataDir}/hub`
  - When `Install` runs
  - Then the registry holds no entry for that path
- [ ] AC-2: install leaves other entries alone
  - Given a registry with an entry for another path
  - When `Install` runs
  - Then that entry stays
- [ ] AC-3: install runs with no registry
  - Given an `Installer` with no `Registry`
  - When `Install` runs
  - Then it succeeds as before
