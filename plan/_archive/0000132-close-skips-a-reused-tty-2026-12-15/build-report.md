# Build report - 0000132-close-skips-a-reused-tty

**Run speed:** standard

## Phases

| Phase | Agents | Model tier | Wall clock |
|-------|--------|------------|------------|
| P0 Discovery | 0 | primary | 2 minutes |
| P1 Plan | 0 | primary | 1 minute |
| P2 Implement | 0 | primary | 2 minutes |
| P3 Validate and Accept | 0 | primary | 1 minute |
| P4 Ship | 0 | primary | not recorded beyond the archive commit |

## Parallelism

The run used none. Both units ran inline, because U2 described U1 and the units shared one tree.

## Self-corrections

None. The new test for U1 failed for the intended reason before the code change.

## Improvement suggestions

- P0: the build-log prose check counts consecutive `Decision` lines as one sentence. List items fixed it.
- P2: a docs-only unit has no class that passes `build-log-check.mjs` without a `RED:` line. Entry 0000914 in `ravintio/zero` files this gap.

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
| Longest CI run (seconds) | 127 (run 49454925482) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 1 | 0 |
| unclassified | unclassified | 1 | 0 |

Retrospective: plan/retrospectives/0000132-close-skips-a-reused-tty-2026-12-15.md
