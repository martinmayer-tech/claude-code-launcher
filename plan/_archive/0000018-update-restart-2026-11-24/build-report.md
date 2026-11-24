# Build report - 0000018-update-restart

Run speed: standard.

## Phases

| Phase | Agents | Tier | Wall clock (minutes) | Parallel batches |
|-------|--------|------|----------------------|------------------|
| P0 Discovery | 0 | primary | 2 | 0 |
| P1 Plan | 0 | primary | 2 | 0 |
| P2 Implement | 0 | primary | 6 | 0 |
| P3 Validate and Accept | 0 | primary | 21 | 0 |
| P4 Ship | 0 | primary | 1 | 0 |

CI duration: 37 seconds (run 45318980380).

## Parallelism

None used. The agent ran every unit inline in one session. The concurrency plan allowed U1, U2, and U3 in one batch, and they ran in sequence, so one batch ran sequentially.

## Self-corrections

None. The agent merged the initiative branch before the PR and resolved the conflicts that step 10 caused in the living docs. It renumbered ADR-0000013 to ADR-0000014, because step 10 took 0000013.

## Improvement suggestions

- P0: a decision row whose fork text holds a passive phrase fails the prose check when the build log quotes it. The agent added the line at archive time, where the check does not run. The chart template could ask for forks without a passive verb.
- P4: run the base merge before the plan phase writes an ADR number, so a concurrent step cannot take the same number.

Postmortems: none

## Inherited failures

The pack suite fails 58 suites on the base commit and on this branch. `baseline-failures.md` in this folder lists each one. No backlog entry files them here, because earlier steps already carry them.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 37 (run 45318980380) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 5 | 0 |
Retrospective: plan/retrospectives/0000018-update-restart-2026-11-24.md
