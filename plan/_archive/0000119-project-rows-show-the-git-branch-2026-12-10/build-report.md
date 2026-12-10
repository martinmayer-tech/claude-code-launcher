# Build report - 0000119-project-rows-show-the-git-branch

**Run speed:** standard

## Phases

| Phase | Model tier | Agents | Wall clock (minutes) | Self-corrections |
|-------|------------|--------|----------------------|------------------|
| P0 | primary | 0 | 0 | 0 |
| P1 | primary | 0 | 0 | 0 |
| P2 | primary and cheaper | 10 | 11 | 0 |
| P3 | primary | 1 | 2 | 0 |
| P4 | primary | 0 | 15 | 0 |

## Parallelism

No phase ran units in parallel. `REQ-002` uses the type that `REQ-001` adds, so the two ran in order.

## Suggestions

- P4: the merge stop and the CI wait set most of the phase time. Resolve header line conflicts in the pack.

Postmortems: `plan/postmortems/2026-12-10-stamp-line-merge-stop-in-step-1.md`

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 1 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 410 (run 48555570080) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 6 | 0 |
| content | inline | 1 | 0 |
| test | cheaper | 2 | 0 |

Retrospective: plan/retrospectives/0000119-project-rows-show-the-git-branch-2026-12-10.md
