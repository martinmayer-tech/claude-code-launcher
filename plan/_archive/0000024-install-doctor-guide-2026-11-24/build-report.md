# Build report - 0000024-install-doctor-guide

Run speed: standard.

## Phases

| Phase | Agents | Tier | Wall clock (minutes) | Parallel batches |
|-------|--------|------|----------------------|------------------|
| P0 Discovery | 0 | primary | 1 | 0 |
| P1 Plan | 0 | primary | 3 | 0 |
| P2 Implement | 0 | primary | 8 | 0 |
| P3 Validate and Accept | 0 | primary | 23 | 0 |
| P4 Ship | 0 | primary | 1 | 0 |

## Parallelism

The code units ran in sequence in the main context, because each builds on the one before. The baseline pack-suite run started at P0 and the HEAD run started after the reports. The two runs overlapped in the background.

## Self-corrections

None.

Postmortems: none

## Suggestions

- P0: the gate-write hook blocked a relative path after `cd`, and it blocked `src/lifecycle/` until the design listed it. Read the repo for the shared packages a step touches before the design gate.
- P2: the prose check rejects any staged doc with a passive phrase or a long sentence, and it scans files beyond the commit. Run `prose-check.mjs check` on each doc before its first commit.
- P3: the pack suites took about 20 minutes in each clean clone. Share one baseline run across concurrent steps.

## Inherited failures

The base commit has 58 failing pack suites. The list is in `baseline-failures.md`. This run adds none. The agent files no backlog entry for them, because they predate the initiative.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 37 (run 45370399040) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 3 | 0 |
| content | primary | 2 | 0 |

Retrospective: plan/retrospectives/0000024-install-doctor-guide-2026-11-24.md
