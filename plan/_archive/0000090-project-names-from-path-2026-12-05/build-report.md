# Build report - 0000090-project-names-from-path

Run speed: standard.

## Phases

| Phase | Wall clock (minutes) | Model tier | Agents |
|-------|----------------------|------------|--------|
| P0 Discovery | 1 | primary | 0 |
| P1 Plan | 1 | primary | 0 |
| P2 Implement | 3 | primary | 0 |
| P3 Validate and Accept | 1 | primary | 1 |
| P4 Ship | 1 | primary | 0 |

## Parallelism

No phase ran units in parallel. The P2 units ran in turn, because most of them share the `cli` or `tui` package build.

## Self-corrections

None in the build log.

## Improvement suggestions

- P2: plan each unit around one production file from P1, so the unit table needs no rewrite in P2.

## Postmortems

Postmortems: none

## Inherited failures

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 109 (run 47464402031) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 7 | 0 |

Retrospective: plan/retrospectives/0000090-project-names-from-path-2026-12-05.md
