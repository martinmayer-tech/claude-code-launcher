---
title: "Feature Brief - Remove repos.json and the root search"
summary: "Replaces the root search and repos.json with the project list, so ccl opens only added projects."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Remove repos.json and the root search

**Feature ID:** 0000051-remove-repo-search

## Business Goal

`ccl open` and `ccl resume` search the roots in `~/.ccl/repos.json`, or `~/d` by default. They can open folders that nobody added as projects. The project list becomes the only source of folders, so `ccl` opens only trusted projects that the human added.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Open by project name | As a ccl user, I run `ccl open {name}` or `ccl resume {name}` with a project name, so that `ccl` opens only projects I added. | must-have | 1 |
| Unknown name fails | As a ccl user, I see `ccl project add` named when a name has no project, so that I know the next step. | must-have | 1 |
| Remove `ccl repos` | As a ccl user, I use `ccl project list` in place of `ccl repos`, so that one command lists my folders. | must-have | 1 |
| Remove the repo config | As a maintainer, I remove the `repos` component and `~/.ccl/repos.json`, so that no code reads `~/.ccl/`. | must-have | 1 |
| Doctor reports the old file | As a ccl user, I see `ccl doctor` report an old `~/.ccl/repos.json` as unused, so that I can delete it. | should-have | 1 |

## Waves

One wave.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| cli | component-pack | existing | Resolve a project name for `open` and `resume`, report the old file in `doctor`, drop `repos` |
| projects | component-pack | existing | Own the project list |
| repos | component-pack | removed | Removed with its data contract |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `~/Library/Application Support/ccl/projects/` | projects | cli reads |
| `~/.ccl/repos.json` | none after this step | nothing reads it |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | projects | Go package call | `Store.Get` finds a project by name |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go |
| Runtime | Go |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | go test |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- `ccl open` and `ccl resume` accept a project name and nothing else.
- Remove the `repos` component, `ccl repos`, `CCL_ROOTS`, the `roots` and `aliases` fields, and the `~/d` default.
- `ccl doctor` reports an old `~/.ccl/repos.json` as unused.

### Out of Scope
- Deleting a user's old `~/.ccl/repos.json`.
- The TUI and the hub removal.

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Coverage | no fall below the current level | `go test -cover` |

## Constraints and Assumptions

### Constraints
- Only `projects` writes project data.
- Destructive data changes need human approval (Hard Limit 4).

### Assumptions
- Nobody uses `ccl` yet, so the step needs no migration or alias.

## Scenario Paths

**Happy path:** The human runs `ccl project add ~/d/app`, then `ccl open app`. The session opens in the project folder.

> `ccl open {name}` finds the project and opens a session.

**First-run path:** A new install has no projects. `ccl open app` fails and names `ccl project add`.

> The error names `ccl project add`.

**Error / sad path:** A name with no project, an invalid name, or a path argument fails with a usage error. Nothing opens.

> The command exits non-zero and opens nothing.

**Cross-session continuity:** The project list is files on disk, so each process reads it. An old `~/.ccl/repos.json` stays on disk and `ccl doctor` reports it.

> Nothing deletes the old file.

## Acceptance Criteria

- [ ] With a fake home that holds a git repo under `~/d` and no project config, `ccl open {repo}` fails and names `ccl project add`.
- [ ] No code reads `~/.ccl/`, except the doctor check that reports the old file by name.
