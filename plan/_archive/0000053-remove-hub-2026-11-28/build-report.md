# Build report - 0000053-remove-hub

Run speed: standard. The initiative session wrote this report at delivery, because step 5 marked its PR ready before the closing push. Its ship Steps 4, 5, and 8 never ran.

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 1 min | 0 |
| P1 Plan | 0 | primary | 2 min | 0 |
| P2 Implement | 1 | primary | 72 min | 0 |
| P3 Validate and Accept | 0 | primary | 0 min | 0 |
| P4 Ship | 0 | primary | 1 min | 0 |

P2 includes the wait for the human to approve three destructive schema changes.

## Parallelism

None. One subagent wrote the doc updates.

## Self-corrections

- 1: `golangci-lint` flagged QF1002 in `CloseAll`. Running the linter with the first test run would have caught it.

## Improvement suggestions

- P0: discovery found the `hub` field in `job.json`, which the chart missed. A chart-time search for every field a removed component writes would list it.
- P4: the step set `ready` before its closing push, so the archive and build report never landed. The merge queue should check for the archive before it merges.

## Postmortems

- plan/postmortems/2026-11-28-destructive-schema-stop-in-step-5.md

## Inherited failures

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 2 | 1 | breach |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 0 | 420 | ok |

Breaches: 1. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

No dispatched units.
