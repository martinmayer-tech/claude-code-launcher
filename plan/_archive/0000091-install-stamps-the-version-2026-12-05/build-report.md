# Build report: 0000091-install-stamps-the-version

**Run speed:** standard

| Phase | Wall clock (minutes) | Model tier | Agents |
|-------|----------------------|------------|--------|
| P0 Discovery | 1 | primary | 0 |
| P1 Plan | 1 | primary | 0 |
| P2 Implement | 2 | primary | 0 |
| P3 Validate and Accept | 1 | primary | 1 |
| P4 Ship | 0 | primary | 0 |

The wall clocks come from the `Wall clock` rows of the build log. The P4 row closed before the PR, so it excludes the CI wait and the archive.

## Parallelism

The run used none. All three units ran inline and in order, because each depends on the one before it (`execution-plan.md`, Concurrency plan).

## Self-corrections

The build log records none.

## Improvements

- P2: give the iteration log its own path, so ship does not replace it.

Postmortems: none

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 158 (run 47464123571) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 3 | 0 |

Retrospective: plan/retrospectives/0000091-install-stamps-the-version-2026-12-05.md
