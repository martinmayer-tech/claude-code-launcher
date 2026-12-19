# Build report - 0000130-resumed-sessions-show-once

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 1 minute | 0 |
| P1 Plan | 0 | primary | 1 minute | 0 |
| P2 Implement | 0 | primary | 3 minutes | 0 |
| P3 Validate and Accept | 0 | primary | 0 minutes | 0 |
| P4 Ship | 0 | primary | 1 minute | 0 |

## Parallelism

None. The plan put each unit in its own batch, because each one used the code of the one before.

## Self-corrections

- Two corrections, both avoidable:
  - A prose check failed on two long sentences in the design and a requirement. The run split them.
  - Two `cli` tests failed because the default session source read the real `~/.claude/sessions` folder. The run closed that source in those tests and listed `src/cli/` in the design.

## Improvement suggestions

- P0: list the paths of tests that open a registry with default sources in the chart row for a registry change.
- P2: the gate hook checked a path before the same command could edit the design. Edit the design in its own command first.

Postmortems: none

Inherited failures: none

CI duration: 208s on PR #104.
## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 208 (run 49455174740) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 2 | 0 |
Retrospective: plan/retrospectives/0000130-resumed-sessions-show-once-2026-12-15.md
