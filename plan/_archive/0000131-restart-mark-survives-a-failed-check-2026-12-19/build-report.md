# Build report - 0000131-restart-mark-survives-a-failed-check

**Run speed:** standard

## Phases

| Phase | Agents | Model tier | Wall clock |
|-------|--------|------------|------------|
| P0 Discovery | 0 | primary | 0 minutes |
| P1 Plan | 0 | primary | 1 minute |
| P2 Implement | 0 | primary | 1 minute |
| P3 Validate and Accept | 0 | primary | 1 minute |
| P4 Ship | 0 | primary | 3 minutes |

## Parallelism

The run used none. Both units ran inline, because U2 described U1 and the units shared one tree.

## Self-corrections

None. The new tests for U1 failed for the intended reason before the code change.

## Improvement suggestions

- P0: the build-log prose check flags a `Decision` line that quotes a long fork text. Entry 0000914 in `ravintio/zero` covers the prose check.
- P1: the chart row did not cover an exited row that a failed check touches. The step added a guard and recorded it as a deviation.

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
| Longest CI run (seconds) | 165 (run 50484831184) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 1 | 0 |
| unclassified | unclassified | 1 | 0 |

Retrospective: plan/retrospectives/0000131-restart-mark-survives-a-failed-check-2026-12-19.md
