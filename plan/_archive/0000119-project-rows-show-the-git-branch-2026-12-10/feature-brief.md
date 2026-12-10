---
title: "Feature Brief - Project rows show the git branch"
summary: "Each project row and ccl project list show the git branch and a dirty mark."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Project rows show the git branch

**Feature ID:** 0000119-project-rows-show-the-git-branch

## Business Goal

The human sees which branch each project sits on, and whether it has uncommitted changes. Today the human must open a shell and run `git status` in each folder.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| TUI branch | As the human, I read the branch on each project row, so that I open no shell. | must-have | 1 |
| List branch | As the human, I read the branch in `ccl project list`, so that scripts and I share one view. | must-have | 1 |

## Target Architecture

- `cli` runs `git` and implements the new `Backend` method.
- `tui` draws the branch and runs no process.
- No component owns new data.

## Scope Boundaries

- In: the TUI row, the `BRANCH` column, and the `branch` and `dirty` JSON fields.
- Out: ahead and behind counts, untracked files, and any new key.
- Deferred: nothing.

## Scenario Paths

**Happy path:** The TUI loads, and each row of a repository shows its branch.

**First-run path:** With no projects, `ccl` runs no `git` process and shows the empty state.

**Error / sad path:** A folder with no repository, a failed `git`, or a 2-second timeout shows no branch.

**Cross-session continuity:** `ccl` stores no git state, so an interrupted session loses nothing.

## Acceptance Criteria

- [ ] A fake backend gives one project branch `main` and dirty, and another no branch. The first row shows `main *`, and the second shows none.
- [ ] The parser reads `--porcelain=v2 --branch` output for a clean branch, a dirty branch, and a detached head.
- [ ] `ccl project list` shows a `BRANCH` column, and `--json` adds `branch` and `dirty`.
