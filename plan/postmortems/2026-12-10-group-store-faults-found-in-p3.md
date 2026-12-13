---
title: "Postmortem: 2026-12-10 - Group store faults found in P3"
summary: "Two faults in the group store passed P2 tests and surfaced in P3, before the PR."
status: "closed"
---
# Postmortem: 2026-12-10 - Group store faults found in P3

**Trigger:** P2 self-correction
**Feature:** 0000122-project-groups
**Date:** 2026-12-10

## Summary

A bad group name read as an invalid project name. A `.DS_Store` file in `groups/` would list as a group. P3 fixed both, so neither shipped.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 13:01 | The group store landed with tests that check the error type only | commit 085fb7d, `src/projects/group_test.go` |
| 13:04 | A run of the built binary printed `invalid project name` for a group name | `plan/current/verification-report.md` |
| 13:05 | The fix landed with a test of the message | commit 241f66f |
| 13:05 | A review found that the store listed any file with a legal name | commit 5ef5a70 |

First missed chance to catch it: the P2 tests, which checked neither the message nor a file that the store did not write.

## 5 whys

1. The group store gave a wrong message and would list a file it did not write.
2. The tests covered only the error type and the files that the store wrote itself.
3. The acceptance criteria named neither the message text nor foreign files in the folder.
4. The requirement rules ask for inputs from the human and not for what else writes into a data folder.

**Gap:** the requirement rules do not ask what other programs write into a new data folder.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Name a bad group name as a group name, and skip `.DS_Store` | done | projects | `src/projects/group.go` | `TestReq001BadGroupNameIsCalledAGroupName` and `TestReq001FinderFileIsNotAGroup` | 241f66f, 5ef5a70 |
| preventive | none, because the other stores of the component read only files and folders that they name or create | none | none | none | none | none |
| detective | none, because the P3 run of the built binary and its review already found both faults before the PR | none | none | none | none | none |
