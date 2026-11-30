# Build report - 0000079-tui-character-per-project

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 3 min | 0 |
| P1 Plan | 0 | primary | 1 min | 0 |
| P2 Implement | 0 | primary | 8 min | 0 |
| P3 Validate and Accept | 1 | primary | 1 min | 0 |
| P4 Ship | 0 | primary | 4 min | 0 |

## Parallelism

The docs edit pass ran on one subagent. P2 ran four inline units in order, because they share one package.

## Self-corrections

0. Five hook stops cost a retry each. The prose check blocked four commits until long sentences shrank. The gate-write hook blocked a relative path after a `cd`. The block-forced-add hook blocked `git add` with a variable.

## Suggestions

- P0: the queue item changed the step scope and title, but the chart row kept the old title. The merge queue's title check then rejects the new PR title. Backlog entry 0000084 files it.
- P2: the chart's `Cast` row and criterion were stale once the queue item arrived. The step logged the row as not applicable. A chart that lists criteria could mark which rows a queue item may replace.
- P3: a real running session needs a Terminal window, so the pseudo-terminal check covered only the empty state. A fake session backend behind a debug flag would let a check see the sprite.

Postmortems: none
Inherited failures: none
## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 67 (run 46382176386) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 4 | 0 |

Retrospective: plan/retrospectives/0000079-tui-character-per-project-2026-11-30.md
