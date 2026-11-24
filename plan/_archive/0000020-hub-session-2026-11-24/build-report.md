# Build report - 0000020-hub-session

Run speed: standard.

## Phases

| Phase | Agents | Tier | Wall clock (minutes) | Parallel batches |
|-------|--------|------|----------------------|------------------|
| P0 Discovery | 0 | primary | 3 | 0 |
| P1 Plan | 0 | primary | 2 | 0 |
| P2 Implement | 0 | primary | 3 | 0 |
| P3 Validate and Accept | 0 | primary | 31 | 0 |
| P4 Ship | 0 | primary | 1 | 0 |

## Parallelism

Three code units ran in sequence, because each calls the one before. The two pack-suite runs in P3 ran at the same time in the background. The baseline run started at P0.

## Self-corrections

None.

Postmortems: none

## Suggestions

- P3: the pack suites took about 30 minutes while other steps ran their own suites on the same machine. Share one baseline run across concurrent steps.
- P4: the gate-write hook blocks a source edit after the archive step. The agent could not point `src/hub/component.yml` at the archive path, so `domainKnowledgePath` still reads `plan/current`. Set that field before the archive step.

## Inherited failures

The base commit has 58 failing pack suites. The list is in `baseline-failures.md`. This run adds none. The agent files no backlog entry for them, because they predate the initiative.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 35 (run 45307275369) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 3 | 0 |

Retrospective: plan/retrospectives/0000020-hub-session-2026-11-24.md
