# Build report - 0000049-project-config

**Run speed:** standard

## Phases

| Phase | Agents spawned | Model tier | Wall clock (minutes) | Parallel batches |
|-------|----------------|-----------|----------------------|------------------|
| P0 Discovery | 0 | primary | 2 | 0 |
| P1 Plan | 0 | primary | 2 | 0 |
| P2 Implement | 0 | primary | 3 | 3 |
| P3 Validate and Accept | 0 | primary | 1 | 1 |
| P4 Ship | 0 | primary | 1 | 0 |

## Parallelism

The execution plan holds three batches. The units ran in order inline in one session, because each unit calls the one before it. No multi-task phase ran sequentially when it could have run in parallel.

## Self-corrections

- 1. Two lint findings in `src/projects/trust.go` and `src/projects/trust_test.go`. Avoidable: a lint run before the code commit would have caught them. Fix `d4103ea`. Postmortem: `plan/postmortems/2026-11-27-lint-after-code-commit.md`. Filed as backlog entry 0000056.

## Improvement suggestions

- P0: none.
- P1: none.
- P2: run the repo linters before each unit commit (backlog entry 0000056).
- P3: none.
- P4: none.

Postmortems: `plan/postmortems/2026-11-27-lint-after-code-commit.md`

Inherited failures: none

OS gap: local macos, CI ubuntu

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 1 (REQ-001) | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 35 (run 45927395352) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 2 | 0 |
| content | primary | 1 | 0 |
| unclassified | unclassified | 0 | 1 |
Retrospective: plan/retrospectives/0000049-project-config-2026-11-27.md
