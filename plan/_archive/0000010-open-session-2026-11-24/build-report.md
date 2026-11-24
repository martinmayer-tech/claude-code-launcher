# Build report - 0000010-open-session

Run speed: standard.

## Phases

| Phase | Agents | Tier | Wall clock (minutes) | Parallel batches |
|-------|--------|------|----------------------|------------------|
| P0 Discovery | 0 | primary | 1 | 0 |
| P1 Plan | 0 | primary | 2 | 0 |
| P2 Implement | 0 | primary | 3 | 0 |
| P3 Validate and Accept | 0 | primary | 22 | 0 |
| P4 Ship | 0 | primary | 1 | 0 |

## Parallelism

Two code units ran in sequence, because the command calls the opener. Two docs units shared a batch in the plan, but the agent wrote them inline. The two pack-suite runs in P3 ran at the same time in the background.

## Self-corrections

None. An earlier session of this step filed the queue item and reported the step complete with no build log, design, or code. This session restarted at P0 and recorded the restart in the build log.

Postmortems: none

## Suggestions

- P0: make the driver's start prompt say that a queue item is not the whole step. The earlier session stopped after it filed the item.
- P3: the baseline run took longer than the Go checks. Start it in the background at the P0 commit, as this run did.

## Inherited failures

The base commit has 58 failing pack suites. The list is in `baseline-failures.md`. This run adds none. The agent files no backlog entry for them, because they predate the initiative.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 33 (run 45301819579) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 2 | 0 |

Retrospective: none
