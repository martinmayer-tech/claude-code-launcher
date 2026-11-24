# Build report - 0000022-hub-supervisor

Run speed: standard.

## Phases

| Phase | Agents | Tier | Wall clock (minutes) | Parallel batches |
|-------|--------|------|----------------------|------------------|
| P0 Discovery | 0 | primary | 1 | 0 |
| P1 Plan | 0 | primary | 1 | 0 |
| P2 Implement | 0 | primary | 27 | 0 |
| P3 Validate and Accept | 0 | primary | 1 | 0 |
| P4 Ship | 0 | primary | 1 | 0 |

## Parallelism

Four code units ran in sequence, because each calls the one before. The baseline run started at P0 and the HEAD run started after U6. The two pack-suite runs ran at the same time in the background.

## Self-corrections

None.

Postmortems: none

## Suggestions

- P2: the prose check rejected five commits for long sentences and passive voice in plan files. Run `prose-check.mjs check` on each plan file before the first commit.
- P2: the build-log check demands RED and GREEN lines for each inline unit, so a docs unit needs plain `Docs written:` lines. Name that form in the implement skill.
- P3: the pack suites took about 20 minutes. Share one baseline run across concurrent steps.

## Inherited failures

The base commit has 58 failing pack suites. The list is in `baseline-failures.md`. This run adds none. The agent files no backlog entry for them, because they predate the initiative.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 35 (run 45323215467) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 4 | 0 |

Retrospective: plan/retrospectives/0000022-hub-supervisor-2026-11-24.md
