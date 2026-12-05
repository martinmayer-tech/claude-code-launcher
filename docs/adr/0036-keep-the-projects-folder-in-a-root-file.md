---
title: "ADR 0000036: Keep the projects folder in a root file that projects owns"
summary: "The projects component stores the projects folder path in a root file beside the motion file."
status: "proposed"
component: "projects"
version: "0.1.0"
---
# ADR-0000036 - Keep the projects folder in a root file that projects owns

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000090-project-names-from-path
**Component:** projects
**File:** `docs/adr/0036-keep-the-projects-folder-in-a-root-file.md`
**Date:** 2026-12-05

## Context

Default project names need a folder to start from. The user must be able to change it. The initiative chart approves a `root` file in the `ccl` data folder.

## Decision

The `projects` component owns a `root` file beside the `motion` file. It holds one absolute path. A missing or unusable value means `~/d`. The component also owns the rule that builds the default name.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| A JSON config file | Holds later settings | A new format and a new parser path | One setting needs no format |
| A fixed `~/d` | No data change | The user can't change it | The chart asks for a setting |

## Affected Components

| Component | Impact |
|-----------|--------|
| projects | Gains the `root` file and the name rule |
| cli | Reads both through the Go API |

## Consequences

**Positive:**
- Both add routes share one rule.

**Negative:**
- The data folder gains one more file.

**Risks:**
- A moved projects folder leaves an old path in the file. New adds then use the folder name.

## Related ADRs

- ADR-0000001 - related-to

## Supersedes

- none
