---
title: "Discovery - 0000093-fix-the-stale-initiative-link"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000093-fix-the-stale-initiative-link

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `source in src/ beside plan/_archive/` |
| Git pre-flight | `feat/0000093-fix-the-stale-initiative-link, cut by the driver from the initiative branch` |
| Skills inbox | `empty` |
| Track | `light` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.25.0`
- Prior features (`plan/_archive/`): the latest are initiative 0000076 and its steps 0000077 to 0000080, dated 2026-11-30
- Constraining ADRs (unless superseded): ADR-0004 and ADR-0014 on agent permissions. No ADR covers this docs change.
- Component / data-ownership map (`docs/`): the change touches the `registry` component docs only. `registry` owns `sessions.json`.

## Link target check

- `grep -rn "plan/current-initiative" src` finds one match: `src/registry/docs/migrations/proposed-waiting-status.md:18`.
- The match is a path in code font. The sentence says that the chart's `## Schema changes` table lists row 3 for `registry`, to add a `waiting` status.
- The proposal names its source as step 3 of initiative 0000063.
- `plan/_archive/0000063-cli-help-and-tui-v2-initiative-2026-11-29/initiative.md` holds that row.
- `plan/_archive/0000076-tui-projects-and-colour-initiative-2026-11-30/initiative.md` has `none` in row 3. It has no `registry` row.
- Entry 0000088 and the chart's `## Decisions` row name the 0000076 archive. Both are wrong about which delivery moved the chart.
