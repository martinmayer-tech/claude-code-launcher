---
title: "Requirement: REQ-001 - git states and list column"
summary: "As the human, I read the branch in `ccl project list`, so that I get the same view as the TUI in text."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - git states and list column

**Feature:** 0000119-project-rows-show-the-git-branch
**Source:** US-002
**Priority:** must-have

## User Story

As the human, I read the branch in `ccl project list`, so that I get the same view as the TUI in text.

## Functional Requirements

- `cli` reads each folder with `git status --porcelain=v2 --branch --untracked-files=no` and a 2-second timeout.
- The branch comes from `# branch.head`. A detached head shows the first 7 characters of `# branch.oid`. Any change line means dirty.
- A failure, a timeout, or a folder with no repository gives no branch.
- The reads run at the same time. `tuiBackend.GitStates` returns them by folder.
- `ccl project list` prints a `BRANCH` column after the name, with `*` when dirty and blank when none.
- `--json` adds `branch` and `dirty` to each project.

## Acceptance Criteria

- [ ] AC-1: the parser reads each form
  - Given sample output for a clean branch, a dirty branch, and a detached head
  - When the parser reads it
  - Then it returns the branch or short hash and the dirty state
- [ ] AC-2: the list shows the column
  - Given a fake `git` runner with a dirty `main` for one project and an error for another
  - When `ccl project list` runs with and without `--json`
  - Then the first shows `main*` and `"dirty": true`, and the second shows no branch

## Input Validation

- [ ] Input source: `git` output
- [ ] Allowed pattern: porcelain version 2 lines
- [ ] Failure behaviour: output with no `# branch.head` line gives no branch
