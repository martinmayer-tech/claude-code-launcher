# Build report: 0000092-script-renders-the-tui-images

**Run speed:** standard

| Phase | Wall clock (minutes) | Model tier | Agents |
|-------|----------------------|------------|--------|
| P0 Discovery | 1 | primary | 0 |
| P1 Plan | 1 | primary | 0 |
| P2 Implement | 5 | primary | 0 |
| P3 Validate and Accept | 2 | primary | 1 |
| P4 Ship | 0 | primary | 0 |

The wall clocks come from the `Wall clock` rows of the build log. The P4 row closed before the PR, so it excludes the CI wait and the archive.

## Parallelism

Both units ran inline and in order, because the docs describe the finished script (`execution-plan.md`, Concurrency plan). The script itself renders captures in parallel.

## Self-corrections

One, in P2. The first script rendered one capture at a time and missed the 30-second target. A timed run on the full capture set before P1 could have avoided it.

## Improvements

- P1: measure a time target on the full input set before you plan the unit.

Postmortems: plan/postmortems/2026-12-06-stale-backlog-index-stop-in-step-3.md

Inherited failures: none

The run reserved id 0000094 and used it for no entry.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 1 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 116 (run 47598797177) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 2 | 0 |

Retrospective: plan/retrospectives/0000092-script-renders-the-tui-images-2026-12-06.md
