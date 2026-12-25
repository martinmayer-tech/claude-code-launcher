# Build report - 0000137-live-sessions-stay-listed

**Run speed:** fast

## Phases

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 6622 minutes, most of it waiting for the human | 0 |
| P1 Plan | 0 | primary | 1 minute | 0 |
| P2 Implement | 2 | cheaper (track A), primary (track B) | 4 minutes | 1 |
| P3 Validate and Accept | 0 | primary | 39 minutes | 1 |
| P4 Ship | 0 | primary | 0 minutes | 0 |

## Parallelism

- P2 ran track A (REQ-001) and track B (REQ-002 and REQ-003) in one batch.
- P1 wrote its artifacts inline in place of the fast batch, because the plan held 3 short requirements.
- P3 ran verification and the security review inline, with the suite in the background.

## Self-corrections

- One correction, avoidable. A second reconcile returned an older exited row beside the live one. A test that reconciled twice would have caught it in the first cycle.

## Improvement suggestions

- P0: list `ravintio-overrides/instructions/` in the component paths when a run may file a repo instruction.
- P2: tell parallel units to commit with a pathspec, so each commit holds one track (entry 0000139).
- P4: write the docs unit's RED and GREEN lines in P2, or log it as a non-inline unit.

Postmortems: `plan/postmortems/2026-12-25-second-reconcile-rework-in-req-002.md`

## Inherited failures

The 58 pack suites in `baseline-failures.md` fail on the base commit and on the branch. They test the RAVINTIO pack repo, not this product. A backlog entry can collect them if the human wants one.

Retrospective: `plan/retrospectives/0000137-live-sessions-stay-listed-2026-12-25.md`

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 1 (REQ-002) | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 0 | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 1 | 0 |
| content | primary | 1 | 0 |
| unclassified | unclassified | 3 | 1 |
