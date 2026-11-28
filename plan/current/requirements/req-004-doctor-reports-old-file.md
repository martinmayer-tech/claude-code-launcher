---
title: "Requirement: REQ-004 - Doctor reports the old file"
summary: "ccl doctor reports an old ~/.ccl/repos.json as unused and deletes nothing."
status: "dropped"
version: "0.1.0"
---
# Requirement: REQ-004 - Doctor reports the old file

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Source:** US-004
**Priority:** should-have

## User Story

As a ccl user, I see `ccl doctor` report an old `~/.ccl/repos.json` as unused, so that I can delete it.

**Dropped on 2026-11-28.** The human removed the `ccl doctor` warning. `ccl` ignores an old `~/.ccl/repos.json` and says nothing about it. No code or test covers this requirement.

## Functional Requirements
- If `~/.ccl/repos.json` exists, `ccl doctor` shows a warning check that names the file and says `ccl` no longer uses it.
- The warning names the fix: delete the file, then run `ccl project add` for each folder.
- If the file is missing, the doctor shows no check for it.
- The check never opens the file and never deletes it.

## Acceptance Criteria
- [ ] AC-1: An old file draws a warning
  - Given a fake home that holds `~/.ccl/repos.json`
  - When `ccl doctor` runs
  - Then the output holds a warning that names the file and says `ccl` no longer uses it
- [ ] AC-2: No file draws no check
  - Given a fake home with no `~/.ccl/` folder
  - When `ccl doctor` runs
  - Then the output holds no line about `repos.json`

## Dependencies
- none
