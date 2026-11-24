# Build report - 0000016-snapshot-restore

Run speed: standard.

## Phases

| Phase | Agents | Tier | Wall clock (minutes) | Parallel batches |
|-------|--------|------|----------------------|------------------|
| P0 Discovery | 0 | primary | 2 | 0 |
| P1 Plan | 0 | primary | 2 | 0 |
| P2 Implement | 0 | primary | 4 | 0 |
| P3 Validate and Accept | 0 | primary | 43 | 0 |
| P4 Ship | 0 | primary | 1 | 0 |

CI duration: 45 seconds (run 45314091240).

## Parallelism

None used. The agent ran every unit inline in one session. The concurrency plan allowed U1 and nothing else in batch 1, and U3 and U4 in one batch. U3 and U4 ran in sequence, so one batch ran sequentially.

## Self-corrections

| Correction | Avoidable |
|------------|-----------|
| `ccl restore` printed a blank first line for a job with no sessions. Execution verification found it. | Yes. An acceptance criterion for the empty list in REQ-003 would have found it in P2. |

## Improvement suggestions

- P1: add an empty-input case to the acceptance criteria of each requirement that prints a list.
- P3: the pack suite takes about 30 minutes in a clean clone. Start the final run as soon as P2 closes and the baseline run ends.

Postmortems: `plan/postmortems/2026-11-24-restore-blank-line-for-empty-job.md`

## Inherited failures

The pack suite fails 58 suites on the base commit and on this branch. `baseline-failures.md` in this folder lists each one. No backlog entry files them here, because earlier steps already carry them.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 1 (REQ-003) | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 45 (run 45314091240) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 3 | 0 |
| unclassified | unclassified | 0 | 1 |
Retrospective: plan/retrospectives/0000016-snapshot-restore-2026-11-24.md
