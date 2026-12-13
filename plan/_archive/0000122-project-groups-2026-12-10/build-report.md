# Build report - 0000122-project-groups

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock |
|-------|--------|------|------------|
| P0 Discovery | 0 | primary | 1 minute |
| P1 Plan | 0 | primary | under 1 minute |
| P2 Implement | 0 | primary | 3 minutes |
| P3 Validate and Accept | 1 | primary | 2 minutes |
| P4 Ship | 0 | primary | about 10 minutes, most of it the CI wait |

## Parallelism

No units ran in parallel. Each unit builds on the one before it, and `help.go` is shared.

## Self-corrections

- A bad group name read as an invalid project name. A test of the message would have prevented it.
- A `.DS_Store` file would list as a group. A test with a foreign file would have prevented it.

## Deviations

- The code units ran with no TDD or improvement-loop subagents.

## Suggestions

- P2: test the message text of each new error.

Postmortems: plan/postmortems/2026-12-10-group-store-faults-found-in-p3.md
Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 2 (REQ-001) | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 456 (run 48552860783) | 420 | breach |

Breaches: 1. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 3 | 0 |
| content | inline | 1 | 0 |
| unclassified | unclassified | 0 | 2 |

Retrospective: plan/retrospectives/0000122-project-groups-2026-12-10.md
