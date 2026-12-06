# Build report - 0000093-fix-the-stale-initiative-link

**Run speed:** standard

| Phase | Agents | Model tier | Wall clock (minutes) |
|-------|--------|------------|----------------------|
| P0 | 0 | primary | 1477 |
| P2 | 0 | primary | 1 |
| P3 | 1 | primary | 2 |
| P4 | 0 | primary | 0 |

P1 was skipped by chart row.

## Parallelism

None. The run had one inline unit, and one subagent for the docs edit pass.

## Self-corrections

None.

## Improvements

- P0: check pre-approved targets at Chart.

## Postmortems

- `plan/postmortems/2026-12-05-wrong-link-target-stop-in-step-4.md`

## Inherited failures

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 1 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 114 (run 47598262082) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 1 | 0 |

Retrospective: plan/retrospectives/0000093-fix-the-stale-initiative-link-2026-12-06.md
