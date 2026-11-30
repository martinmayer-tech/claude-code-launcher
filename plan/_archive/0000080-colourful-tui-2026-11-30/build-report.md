# Build report - 0000080-colourful-tui

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 2 min | 0 |
| P1 Plan | 0 | primary | 1 min | 0 |
| P2 Implement | 0 | primary | 10 min | 0 |
| P3 Validate and Accept | 1 | primary | 2 min | 0 |
| P4 Ship | 0 | primary | 1 min | 0 |

## Parallelism

The docs edit pass ran on one subagent. P2 ran four inline units in order, because they share one package.

## Self-corrections

0. Four hook stops cost a retry each. The gate-write hook blocked two commands that used a relative path after a `cd`. The prose check blocked commits until long sentences and passives shrank. `freeze` and `scripts/coverage-gate.sh` waited on stdin and the agent stopped them. The agent also logged a lint result before the unit was complete, then removed the lines and logged them after the real run.

## Suggestions

- P0: backlog entry 0000057 already files the gate-write `cd` block, and it recurred twice. Raise its priority.
- P2: a script that renders the captured frames with `freeze` would end the hand-written loop. Backlog entry 0000085 files it.
- P3: the pseudo terminal run proved the background query and `NO_COLOR` output. A debug backend with fake sessions would let it also check the badges.

Postmortems: none
Inherited failures: none
## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 115 (run 46386635782) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 4 | 0 |

Retrospective: plan/retrospectives/0000080-colourful-tui-2026-11-30.md
