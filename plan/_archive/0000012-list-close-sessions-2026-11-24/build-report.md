# Build report - 0000012-list-close-sessions

Run speed: standard.

## Phases

| Phase | Agents | Tier | Wall clock (minutes) | Parallel batches |
|-------|--------|------|----------------------|------------------|
| P0 Discovery | 0 | primary | 2 | 0 |
| P1 Plan | 0 | primary | 2 | 0 |
| P2 Implement | 0 | primary | 6 | 0 |
| P3 Validate and Accept | 0 | primary | 27 | 0 |
| P4 Ship | 0 | primary | 1 | 0 |

## Parallelism

Three code units ran in sequence inline. The plan put the terminal unit and the sessions unit in one batch, but the agent wrote them one after the other. The baseline run and the clean-clone run of the pack suite ran at the same time in the background.

## Self-corrections

None. The agent changed one plan detail in P2. A matching `claude` process now wins over its child processes in the tty check. The agent updated the design, REQ-002, and ADR 0000011 to match.

Postmortems: none

## Suggestions

- P0: pass a background `timeout` of 7200000 for the baseline run. The 10 minute default stopped it (backlog entry 0000028).
- P3: start the clean-clone run as soon as the P2 commit lands, so the wait overlaps the security review.

## Inherited failures

The base commit has 58 failing pack suites. The list is in `baseline-failures.md`. This run adds none. The agent files no backlog entry for them, because they predate the initiative.

Retrospective: `plan/retrospectives/0000012-list-close-sessions-2026-11-24.md`

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 33 (run 45307231395) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 3 | 0 |
