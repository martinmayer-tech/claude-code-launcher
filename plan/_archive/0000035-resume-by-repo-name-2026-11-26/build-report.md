# Build report - 0000035-resume-by-repo-name

Run speed: standard.

## Phases

| Phase | Agents | Model tier | Wall clock (minutes) | Parallel batches |
|-------|--------|------------|----------------------|------------------|
| P0 Discovery | 0 | primary | 1 | 0 |
| P1 Plan | 0 | primary | 1 | 0 |
| P2 Implement | 0 | primary | 68 | 0 |
| P3 Validate and Accept | 0 | primary | 0 | 0 |
| P4 Ship | 0 | primary | 0 | 0 |

Most of P2 went on waiting for the full pack suite in a clean clone. It ran twice, once for the baseline and once after the change.

## Self-corrections

- One prose-check rejection of the build log at P0, and one of `design.md`. Both were avoidable. The agent wrote long lines.
- One build-log wall-clock rejection at P4. It was avoidable. The agent typed End times by hand.
- One merge conflict with the initiative branch at P4. It was not avoidable, because steps 3 and 4 merged in parallel.

## Improvement suggestions

- P2: run the baseline suite at P0 in a detached process, so the full run later has no wait.
- P4: have `build-log-check.mjs` print the computed wall clock beside each finding.

## Inherited failures

57 suites fail on the base commit. The list is in `baseline-failures.md` in this folder. A backlog entry for them is not filed.

Postmortems: none
Retrospective: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 11 (run 45779754401) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| unclassified | unclassified | 1 | 0 |
