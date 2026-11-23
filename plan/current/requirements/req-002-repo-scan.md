---
title: "Requirement: REQ-002 - Repo scan"
summary: "ccl repos lists the git repos under the roots and the aliases."
status: "active"
version: "0.2.0"
---
# Requirement: REQ-002 - Repo scan

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000008-repo-catalogue
**Source:** US-002
**Priority:** must-have

## User Story

As an operator, I run `ccl repos --json`, so that I see every git repo under my roots.

## Functional Requirements
- `repos.Scan(roots, aliases)` reads the direct children of each root. It keeps each child that is a folder and holds `.git` as a folder or a file.
- The scan skips a child whose name fails the name rule.
- A root that does not exist adds no repo and returns no error.
- Each alias adds one repo whose path is the alias target. The scan keeps it only if the target is a folder that holds `.git`.
- The scan removes a repeat of the same name and path, and sorts the result by name, then by path. A repo that an alias also names appears under both names.
- `ccl repos` prints one `name  path` line for each repo. `ccl repos --json` prints `{"roots":[...],"repos":[{"name","path"}]}`.

## Acceptance Criteria
- [ ] AC-1: Git folders only
  - Given a root that holds a git repo, a plain folder, and a file
  - When `Scan` runs
  - Then only the git repo appears
- [ ] AC-2: A worktree counts
  - Given a child whose `.git` is a file
  - When `Scan` runs
  - Then the child appears
- [ ] AC-3: JSON output
  - Given `CCL_ROOTS` names a root with two repos
  - When the operator runs `ccl repos --json`
  - Then stdout is one JSON object that lists both repos and exit code 0

## Dependencies
- REQ-001 for the roots.
