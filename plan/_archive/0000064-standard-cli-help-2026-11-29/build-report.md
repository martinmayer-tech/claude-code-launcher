# Build report - 0000064-standard-cli-help

Run speed: standard.

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 1 min | 0 |
| P1 Plan | 0 | primary | 1 min | 0 |
| P2 Implement | 0 | primary | 3 min | 0 |
| P3 Validate and Accept | 0 | primary | 1 min | 0 |
| P4 Ship | 0 | primary | 1 min | 0 |

## Parallelism

None. The agent ran each unit inline. The docs unit depends on the code unit, so the plan has two batches.

## Self-corrections

- 0.

## Improvement suggestions

- P0: run `prose-check.mjs check --files {file}` after each write. Four documents failed the commit hook on their first try (backlog entry 0000067).
- P1: write from the repo root. A `cd` before a heredoc blocked one command.
- P4: stage with literal paths and commit the build log before `git rm -r plan/current`.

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
| Longest CI run (seconds) | 0 | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| unclassified | unclassified | 2 | 0 |
Retrospective: plan/retrospectives/0000064-standard-cli-help-2026-11-29.md
