---
title: "ADR 0000030: The projects component owns the motion setting"
summary: "The projects component stores the motion setting in a file beside the projects folder."
status: "accepted"
component: "projects"
version: "0.1.0"
---
# ADR-0000030 - The projects component owns the motion setting

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Component:** projects
**File:** `docs/adr/0000030-{slug}.md`
**Date:** 2026-11-28

## Context

The `motion` setting belongs to the human, not to one project. The `tui` component owns no data (ADR-0000027). The chart assigns the file to the `projects` component, outside any project folder.

## Decision

The `projects` component owns `~/Library/Application Support/ccl/motion`, a sibling of the `projects/` folder. The file holds `on` or `off`. A missing file or any other text means on. `Store.Motion` reads it and `Store.SetMotion` writes it. The `cli` component passes the value to `tui.Run`. The flag `--no-motion` overrides the file.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| A file inside `projects/` | One folder | A project named `motion` would collide with it | The chart puts the file outside any project folder. |
| A new component for settings | Clear owner | A component for one value | One owner exists already. |

## Affected Components

| Component | Impact |
|-----------|--------|
| projects | Owns the file and adds two methods. |
| cli | Adds `ccl motion` and reads the setting. |

## Consequences

**Positive:**
- One owner for the data, and no collision with a project name.

**Negative:**
- The `projects` component now holds a value that no project owns.

**Risks:**
- A future setting may deserve its own component.

## Related ADRs

- ADR-0000026 - related-to
- ADR-0000029 - related-to

## Supersedes

- none

## Superseded By

- none
