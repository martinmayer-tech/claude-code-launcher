---
title: "ADR 0000037: The projects component owns the projects folder setting"
summary: "The projects component stores the projects folder in a root file and computes the default project name."
status: "accepted"
component: "projects"
version: "0.1.0"
---
# ADR-0000037 - The projects component owns the projects folder setting

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000090-project-names-from-path
**Component:** projects
**File:** `docs/adr/0000037-projects-owns-the-projects-folder-setting.md`
**Date:** 2026-12-06

## Context

A default project name now depends on a projects folder that the user can set. Both `ccl project add` and the TUI need the same name. The `tui` component owns no data and imports no other component (ADR-0000027).

## Decision

The `projects` component owns `~/Library/Application Support/ccl/root`, a sibling of the `motion` file. The file holds one absolute path. A missing file means `~/d`. A file that holds anything else is an error. `projects.DefaultName` computes the name, and the TUI asks its backend for it.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Fall back to `~/d` for a bad file | No error | A wrong name with no warning | A wrong name is hard to notice and fix later |
| A copy of the rule in `tui` | No new call | Two rules, and `tui` would read data | ADR-0000027 |

## Affected Components

| Component | Impact |
|-----------|--------|
| projects | Owns the file and the name rule |
| cli | Adds `ccl project root` |
| tui | `Backend` gains `DefaultName` |

## Consequences

**Positive:**
- One rule gives the name in the command and the TUI.

**Negative:**
- A damaged `root` file stops an add without `--name`.

**Risks:**
- Two folders can give one name.

## Related ADRs

- ADR-0000030 - related-to
- ADR-0000027 - depends-on

## Supersedes

- none

## Superseded By

- none
