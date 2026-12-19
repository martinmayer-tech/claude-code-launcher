---
title: "Build report: 0000133 - Wide project names fit the row"
summary: "Phase timings, parallelism, and the closed backlog entry for step 4."
---
# Build report: 0000133-wide-project-names-fit-the-row

Run speed: standard.

## Phases

| Phase | Agents | Tier | Wall clock |
|-------|--------|------|-----------|
| P0 Discovery | 0 | primary | 2 minutes |
| P1 Plan | 0 | primary | 1 minute |
| P2 Implement | 0 | primary | 1 minute |
| P3 Validate and Accept | 0 | primary | 1 minute |
| P4 Ship | 0 | primary | 1 minute |

## Parallelism

None used. The step wrote only documents.

## Self-corrections

Three commits failed the prose check and one build-log check failed. All were avoidable. The prose check flags a 27-word fork name that the decision-row check needs verbatim.

## Improvements

- P0: the decision-row check and the sentence limit conflict for a long fork name.

## Metrics note

The `CI duration` line records the 10 second `prose` run. The `gates` job ran 2 minutes 10 seconds.

Postmortems: none.
Inherited failures: none.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 10 (run 49454607381) | 420 | ok |

Breaches: 0. The gate reports and does not block.

Retrospective: plan/retrospectives/0000133-wide-project-names-fit-the-row-2026-12-15.md
