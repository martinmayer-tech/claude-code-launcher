---
title: "Feature Brief - Project config and ccl project commands"
summary: "Adds ccl project add, list, and remove, with one config folder for each trusted project."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Project config and ccl project commands

**Feature ID:** 0000049-project-config

## Business Goal

`ccl` opens any folder under a search root, whether or not Claude Code trusts it. After this step, `ccl` keeps a list of projects that the human added on purpose. A project is a local folder that Claude Code trusts. This keeps it apart from Projects in the Claude apps.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Add a project | As a ccl user, I run `ccl project add {path}`, so that `ccl` knows a folder that Claude Code trusts. | must-have | 1 |
| Trust check | As a ccl user, I want `ccl project add` to refuse a folder that Claude Code has not trusted, so that `ccl` never opens an untrusted folder. | must-have | 1 |
| List projects | As a ccl user, I run `ccl project list`, so that I see each project and its folder. | must-have | 1 |
| Remove a project | As a ccl user, I run `ccl project remove {name}`, so that `ccl` forgets a project and keeps the folder. | must-have | 1 |

## Waves

One wave.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| projects | component-pack | new | Reads `~/.claude.json` for the trust check. Owns the project folders. Adds, lists, gets, and removes a project. |
| cli | component-pack | existing | Registers `ccl project add`, `list`, and `remove`. Opens the first session after an add. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `~/Library/Application Support/ccl/projects/{name}/` | projects | none |
| `~/.claude.json` | Claude Code | projects reads it and never writes it |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | projects | Go call | `Store.Add`, `Store.List`, `Store.Remove`, and `projects.CheckTrusted` |
| cli | sessions | Go call | `Opener.Open` opens the first session in the project folder |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go |
| Testing | go test |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- `ccl project add {path} [--name {name}]`, `ccl project list`, and `ccl project remove {name}`.
- The trust check against the folder's own entry in `~/.claude.json`.
- The data store `~/Library/Application Support/ccl/projects/{name}/` with a `path` file.
- The first session opens after an add.
- The definition of a `ccl` project in the docs and help text.

### Out of Scope
- The Remote Control setting (step 2).
- Removal of `repos.json` and the root search (step 3).
- A TUI (step 4).

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Fail closed | A missing `~/.claude.json`, `projects` key, or flag never passes the check | CI test with fakes |

## Constraints and Assumptions

### Constraints
- No new Go module.
- The `projects` component alone writes the projects folder. No file holds config for more than one project.
- The component never writes `~/.claude.json`.

### Assumptions
- `~/.claude.json` holds `projects`, an object keyed by absolute folder path, and each value has a boolean `hasTrustDialogAccepted`.

## Scenario Paths

**Happy path:** The human trusts a folder in Claude Code, then runs `ccl project add ~/d/app`. The command creates the project folder, writes the `path` file, and opens the first session.

> `ccl project list` in a new process shows the project.

**First-run path:** No `projects/` folder exists.

> `ccl project add` creates it. `ccl project list` prints an empty list.

**Error / sad path:** The folder's own entry lacks trust, `~/.claude.json` is missing, it has no `projects` key, or the name exists.

> The command fails, names the file and key or the name, and writes nothing. If only the session open fails, the project stays and the exit code is non-zero.

**Cross-session continuity:** Each command runs in its own process.

> Each project is one folder on disk, so every later process reads it.

## Acceptance Criteria

- [ ] With a fake `~/.claude.json`, `ccl project add` fails for a folder whose own entry lacks trust, even when Claude Code trusts its parent.
- [ ] `ccl project add` fails with the file and key named when `~/.claude.json` has no `projects` key.
- [ ] After `ccl project add`, `ccl project list` shows the project in a new process.
