---
title: "Feature Brief - Project names from the path"
summary: "ccl project add names a nested folder after its path under the projects folder."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Project names from the path

**Feature ID:** 0000090-project-names-from-path

## Business Goal

`ccl project add` names a project after its last folder only. Nested folders then get generic names such as `app` or `zero`. On 2026-12-01 the human renamed eight projects by hand for this reason.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Projects folder setting | As a launcher user, I show or set the projects folder, so that names start from my own root | should-have | 1 |
| Default name from the path | As a launcher user, I add a nested folder and get a name from its path, so that I know its repo | should-have | 1 |
| Same default in the TUI | As a TUI user, I see the same default name in the add prompt, so that both routes agree | should-have | 1 |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| projects | component-pack | existing | Owns the `root` file and builds the default name |
| cli | component-pack | existing | Adds `ccl project root` and uses the default name |
| tui | component-pack | existing | Fills the name prompt from its backend |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `root` file in the ccl data folder | projects | cli |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go |
| Testing | go test |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- `ccl project root [path]`
- The default name for `ccl project add` and the TUI add prompt
- Help pages and living docs

### Out of Scope
- A rename of any existing project
- A setting for the root in the TUI

### Deferred
- Nothing deferred

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Latency | `ccl --help` stays under 0.5 seconds | timed run |
| Coverage | 80% of statements or more | `scripts/coverage-gate.sh` |

## Constraints and Assumptions

### Constraints
- `projects` links no third-party module and imports no other component.
- `tui` imports no other component.

### Assumptions
- A name with a character outside the name rule still needs `--name`.

## Scenario Paths

**Happy path:** The human runs `ccl project add ~/d/ravintio/zero`. The command saves the project as `ravintio-zero`.

**First-run path:** No `root` file exists. The projects folder is then `~/d`.

**Error / sad path:** A path part holds a space. The command rejects the name and points to `--name`.

**Cross-session continuity:** The `root` file persists. A write goes through a temporary file and a rename.

## Acceptance Criteria

- [ ] A folder nested under the projects folder gets its relative path, joined with hyphens
- [ ] A folder directly under the projects folder keeps its own name
- [ ] A folder outside the projects folder, or the projects folder itself, keeps its own name
- [ ] `--name` overrides the default
- [ ] `ccl project root` prints `~/d` as a full path when no setting exists
- [ ] `ccl project root {path}` saves an existing folder, and later adds use it
- [ ] The TUI add prompt shows the same default name
- [ ] No existing project changes its name
