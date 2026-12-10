---
title: "ADR 0000042: The projects component owns the project groups"
summary: "Each group is one file of project names in a groups folder. The projects store updates it on rename and remove."
status: "proposed"
component: "projects"
version: "0.1.0"
---
# ADR-0000042 - The projects component owns the project groups

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000122-project-groups
**Component:** projects
**File:** `docs/adr/0000042-projects-owns-the-project-groups.md`
**Date:** 2026-12-10

## Context

The human opens the same set of projects often. A group names projects, so a project rename or remove changes what a group means.

## Decision

The `projects` component owns `~/Library/Application Support/ccl/groups/`, beside `projects/`. Each file `groups/{group}` holds one project name per line. `Store.Rename` and `Store.Remove` update each group that names the project, so the command line and the TUI behave the same.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| A group file in each project folder | A remove needs no second write | The folder holds no order for the group | The command opens projects in the saved order |
| One JSON file for all groups | One read | One bad write damages every group | ADR-0000023 rejected a shared file for this reason |

## Affected Components

| Component | Impact |
|-----------|--------|
| projects | Owns the new folder |
| cli | Adds `ccl group` and `ccl open --group` |

## Consequences

**Positive:**
- Each group write replaces one file only.

**Negative:**
- A project rename or remove reads every group file.

**Risks:**
- A fault after the project write leaves an old name in a group.

## Related ADRs

- ADR-0000023 - extends

## Supersedes

- none

## Superseded By

- none
