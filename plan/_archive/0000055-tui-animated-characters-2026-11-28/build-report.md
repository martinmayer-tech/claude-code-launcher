# Build report - 0000055-tui-animated-characters

Run speed: standard.

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 2 min | 0 |
| P1 Plan | 0 | primary | 2 min | 0 |
| P2 Implement | 0 | primary | 4 min | 0 |
| P3 Validate and Accept | 1 | primary | 4 min | 0 |
| P4 Ship | 0 | primary | not measured at close | 0 |

## Parallelism

None. The agent ran each unit inline. The two units of batch 1 touched `go.mod` through the tui unit only, so they could have run in parallel, but each took under a minute.

## Self-corrections

- 1: lint flagged three ineffectual assignments in a test file. The agent could have avoided it by running `golangci-lint` before the first commit.

## Improvement suggestions

- P0: `plan/.orchestrator-active` must exist before the gate-write hook accepts any plan write, so the agent writes it alone first.
- P1: the gate-write hook resolves a relative path from the shell folder, so a `cd` before a heredoc blocks the write. Write from the repo root.
- P2: run `golangci-lint` with the first test run.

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
| Longest CI run (seconds) | 75 (run 46150434602) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| unclassified | unclassified | 5 | 0 |
Retrospective: plan/retrospectives/0000055-tui-animated-characters-2026-11-28.md
