# Build report - 0000101-fix-the-stale-chart-link

**Run speed:** standard

| Phase | Agents | Model tier | Wall clock (minutes) |
|-------|--------|------------|----------------------|
| P0 | 0 | primary | 1 |
| P2 | 0 | primary | 1 |
| P3 | 0 | primary | 1 |
| P4 | 0 | primary | 0 |

P1 was skipped by chart row.

## Parallelism

None. The run had one inline unit.

## Self-corrections

None.

## Improvements

- P0: list the component manifest in Component Paths when the step bumps a component version. Filed as Zero backlog entry 0000851.

## Postmortems

Postmortems: none

## Inherited failures

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 91 (run 47830464320) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 1 | 0 |

Retrospective: plan/retrospectives/0000101-fix-the-stale-chart-link-2026-12-07.md
