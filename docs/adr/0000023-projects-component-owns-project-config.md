---
title: "ADR 0000023: The projects component owns the project config"
summary: "A new projects component owns one folder per project and no file holds config for more than one project."
status: "accepted"
component: "projects"
version: "0.1.0"
---
# ADR-0000023 - The projects component owns the project config

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Component:** projects
**File:** `docs/adr/0000023-projects-component-owns-project-config.md`
**Date:** 2026-11-27

## Context

`ccl` finds repos through `~/.ccl/repos.json`. Later steps add per-project settings, such as Remote Control. A shared file would force every setting change to rewrite config for all projects.

## Decision

A new `projects` component owns `~/Library/Application Support/ccl/projects/`. Each project is one folder named after the project. The folder holds a `path` file with the absolute folder path. Each later setting gets its own file in that folder. No file holds config for more than one project. Only `projects` writes the folder.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| One JSON file for all projects | One read | One writer rewrites all config. A bad write damages every project. | The human set the folder layout on 2026-11-27 |
| Extend `repos` | No new component | `repos` owns the data that step 3 removes | Step 3 would have to untangle it |

## Affected Components

| Component | Impact |
|-----------|--------|
| projects | New. Owns the folder. |
| cli | Calls `projects` for `ccl project`. |

## Consequences

**Positive:**
- A write touches one project only.
- Later settings add a file and need no schema change.

**Negative:**
- A list reads one file per project.

**Risks:**
- A hand-edited `path` file can hold a bad path. The list reports it and names the folder.

## Related ADRs

- ADR-0000024 - related-to

## Supersedes

- none

## Superseded By

- none
