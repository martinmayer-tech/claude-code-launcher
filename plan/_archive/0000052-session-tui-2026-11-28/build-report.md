# Build report - 0000052-session-tui

**Run speed:** standard

## Phases

| Phase | Agents | Model tier | Wall clock (minutes) |
|-------|--------|------------|----------------------|
| P0 Discovery | 0 | primary | 4 |
| P1 Plan | 0 | primary | 1 |
| P2 Implement | 0 | primary | 9 |
| P3 Validate and Accept | 1 | primary | 2 |
| P4 Ship | 0 | primary | 1 |

## Parallelism

None. Each unit depends on the one before it, so the four units ran in four batches. The agent ran each unit inline in its own context.

## Self-corrections

- The first frame showed `no projects` before the load ended. The agent added a loading line and a test. The fix was avoidable with a first-frame test.
- The plan check failed on a story with no source and on a batch order. Both were avoidable.

## Improvement suggestions

- P2: write a RED line and a GREEN line for each inline unit. The units logged `Done:` lines only.
- P3: run the pseudo terminal check before the docs, so a start-up delay shows earlier.

Postmortems: none
Inherited failures: none
Retrospective: plan/retrospectives/0000052-session-tui-2026-11-28.md

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 68 (run 46148917707) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| unclassified | unclassified | 5 | 0 |
