---
title: "Requirement: REQ-002 - remove by repo path"
summary: "The registry gains RemoveByRepoPath, which deletes the entries for one repo path."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - remove by repo path

**Feature:** 0000099-sessions-match-by-session-id
**Source:** US-002
**Priority:** must-have

## User Story

As a `ccl` user, I run `ccl install`, so that the old `hub` entry leaves the list.

## Functional Requirements

- `Registry.RemoveByRepoPath(path)` deletes every entry whose repo path equals `path`.
- It returns the number of entries it removed.
- A path with no entry removes nothing and returns no error.

## Acceptance Criteria

- [ ] AC-1: the entry for the path goes
  - Given a registry with a `hub` entry for path `/x/hub` and a second entry
  - When `RemoveByRepoPath("/x/hub")` runs
  - Then it returns 1 and the second entry stays
- [ ] AC-2: an unknown path is not an error
  - Given a registry with no entry for `/y`
  - When `RemoveByRepoPath("/y")` runs
  - Then it returns 0 and no error
