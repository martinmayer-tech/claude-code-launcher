# Build report - 0000120-waiting-sessions-show-how-long

Run speed: standard.

## Phases

| Phase | Agents | Tier | Minutes |
|-------|--------|------|---------|
| P0 | 0 | primary | 1 |
| P1 | 0 | primary | 1 |
| P2 | 15 | primary and cheaper | 7 |
| P3 | 1 | primary | 2 |
| P4 | 0 | primary | 0 |

## Parallelism

No batch ran in parallel. Each requirement built on the one before it, as the concurrency plan states. The refactor and review calls for one requirement ran in the foreground, one after the other.

## Self-corrections

- REQ-001: a huge `statusUpdatedAt` passed the registry. It was avoidable with a range line in the requirement.

## Suggestions

- P1: state both bounds for a numeric input.
- P2: run a requirement this small as one inline unit, once the pack allows it.

Postmortems: `plan/postmortems/2026-12-10-unbounded-wait-start-in-step-2.md`

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 1 (REQ-001) | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 157 (run 48562902768) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 1 | 0 |
| code | primary | 9 | 1 |
| content | inline | 1 | 0 |
| test | cheaper | 3 | 0 |

Retrospective: `plan/retrospectives/0000120-waiting-sessions-show-how-long-2026-12-10.md`
