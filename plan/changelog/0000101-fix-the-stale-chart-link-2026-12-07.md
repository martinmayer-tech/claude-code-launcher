# Changelog (0000101-fix-the-stale-chart-link, 07 Dec 2026)

**Feature:** Fix the stale chart link in the projects proposal
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- The `projects` migration proposal `proposed-projects-root-setting.md` now cites the archived chart of initiative 0000089.
- The `projects` component version is 0.4.1.

## Why

The old path, `plan/current-initiative/initiative.md`, named whichever initiative was active. A reader no longer reached the chart that holds the cited row.

## Deviations

- `design.md` gained `src/projects/component.yml` in its component paths, for the version bump.

## Validation results

- `grep -rn "plan/current-initiative" src` finds no match.
- The Go CI gates pass. Coverage is 92.1%.

## Skipped phases

- P1, by chart row for step 3
