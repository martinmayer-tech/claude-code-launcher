# Build report - 0000078-tui-project-actions

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 2 min | 0 |
| P1 Plan | 0 | primary | 2 min | 0 |
| P2 Implement | 0 | primary | 12 min | 0 |
| P3 Validate and Accept | 1 | primary | 2 min | 1 |
| P4 Ship | 0 | primary | 3 min | 0 |

## Parallelism

The docs edit pass ran on one subagent. P2 ran five inline units in order. U-store and U-tui share no files and could have run together. One session ran them in turn.

## Self-corrections

0. Three hook stops cost a retry each. The gate-write hook blocked a relative path after a `cd`. The block-forced-add hook blocked `git add` with a variable. The prose check blocked three commits until the long sentences shrank.

## Suggestions

- P0: write the sentinel files before any other write, because the gate-write hook blocks the build log until they exist.
- P1: the chart said `textinput` adds no module. The package imports `github.com/atotto/clipboard`. A chart that lists a package could check its import tree with `go list -deps`.
- P3: the pseudo-terminal check cannot read spaces from Bubble Tea's diff output. A frame dump through the capture test reads the screen better.

Postmortems: none
Inherited failures: none
## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 79 (run 46378895949) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 5 | 0 |

Retrospective: plan/retrospectives/0000078-tui-project-actions-2026-11-30.md
