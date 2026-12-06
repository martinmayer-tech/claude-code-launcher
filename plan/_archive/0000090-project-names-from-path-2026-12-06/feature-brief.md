---
title: "Feature Brief - Project names from the path"
summary: "ccl project add names a nested folder after its path under the projects folder."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Project names from the path

**Feature ID:** 0000090-project-names-from-path

## Business Goal

`ccl project add` names a project after its last folder only. Nested folders get generic names such as `app`. On 2026-12-01 the human renamed eight projects by hand for this reason.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Default name from the path | As a `ccl` user, I add a nested folder, so that its name shows its repo | should-have | 1 |
| Projects folder setting | As a `ccl` user, I set the projects folder, so that names start below it | should-have | 1 |
| TUI add prompt | As a TUI user, I add a project, so that the name prompt offers the same name as the command | should-have | 1 |

## Scope Boundaries

### In Scope

- `ccl project root [path]`, with `~/d` as the default
- The new default name in `ccl project add` and in the TUI add prompt
- Tests, help pages, the user guide, and component docs

### Out of Scope

- Renaming existing projects

### Deferred

- Nothing deferred

## Scenario Paths

**Happy path:** `ccl project add ~/d/ravintio/zero` saves the project as `ravintio-zero`.

**First-run path:** No `root` file exists, so the projects folder is `~/d`.

**Error / sad path:** The joined name fails the name rule or already exists. The command fails, saves nothing, and `--name` sets another name.

**Cross-session continuity:** `ccl` writes the `root` file through a temporary file and a rename, so an interrupted write leaves the old value.

## Acceptance Criteria

- [ ] `ccl project add` names a nested folder under the projects folder by joining its relative path with hyphens.
- [ ] It names a folder directly under the projects folder, or outside it, after the folder.
- [ ] `--name` overrides the default name.
- [ ] `ccl project root` prints the projects folder, which is `~/d` until `ccl project root {path}` sets another.
- [ ] The TUI name prompt offers the same default name as `ccl project add`.

## Source

Backlog entry 0000086, filed 2026-12-01.
