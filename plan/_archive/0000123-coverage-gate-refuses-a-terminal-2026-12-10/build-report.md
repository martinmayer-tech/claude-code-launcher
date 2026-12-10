# Build report - 0000123-coverage-gate-refuses-a-terminal

**Run speed:** standard

## Phases

| Phase | Model tier | Agents | Wall clock (minutes) | Self-corrections |
|-------|------------|--------|----------------------|------------------|
| P0 | primary | 0 | 1 | 0 |
| P1 | primary | 0 | 1 | 0 |
| P2 | primary | 0 | 2 | 0 |
| P3 | primary | 1 | 1 | 0 |
| P4 | primary | 0 | 4 | 0 |

## Parallelism

No phase ran units in parallel. `U2` describes `U1`, so the two ran in order.

## Suggestions

- P2: give a documentation unit a failing check before its edit. `U2` had none, so the ship check failed until the log recorded it.
- P4: the CI run took 175 seconds and set most of the phase time.

Postmortems: none

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 175 (run 48552048092) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 1 | 0 |
Retrospective: plan/retrospectives/0000123-coverage-gate-refuses-a-terminal-2026-12-10.md
