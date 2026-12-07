---
title: "Discovery - 0000101-fix-the-stale-chart-link"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000101-fix-the-stale-chart-link

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `Source in src/ beside plan/_archive/` |
| Git pre-flight | `feat/0000101-fix-the-stale-chart-link, cut by the driver from the initiative branch. Clean tree.` |
| Skills inbox | `empty` |
| Track | `light` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.27.1`
- Prior features (`plan/_archive/`): 0000089 to 0000093 shipped on 2026-12-05 and 2026-12-06. Entry 0000093 fixed the same kind of stale initiative link.
- Constraining ADRs (unless superseded): none touch this change.
- Component / data-ownership map (`docs/`): `projects` owns the file under change. The change touches no data.

### Step findings

- Backlog entry 0000095 names line 18 of `src/projects/docs/migrations/proposed-projects-root-setting.md`. It cites `plan/current-initiative/initiative.md`.
- The chart's `## Decisions` row fixes the target: `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md`. That archive folder exists.
- The check is `grep -rn "plan/current-initiative" src` with no match.
- The queue holds no item for step 3.
