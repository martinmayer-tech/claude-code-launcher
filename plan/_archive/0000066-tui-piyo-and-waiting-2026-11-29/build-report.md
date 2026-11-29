# Build report - 0000066-tui-piyo-and-waiting

Run speed: standard.

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 1 min | 0 |
| P1 Plan | 0 | primary | 0 min | 0 |
| P2 Implement | 0 | primary | 5 min | 0 |
| P3 Validate and Accept | 0 | primary | 1 min | 0 |
| P4 Ship | 0 | primary | 0 min | 0 |

P4 continues past its logged end to the closing push and the CI wait of about 4 minutes.

## Parallelism

None. The agent ran each unit inline. The plan put the registry and tui units in one batch, and the agent ran them in sequence.

## Self-corrections

- 0.

## Improvement suggestions

- P0: a Decisions row that holds a passive verb breaks the prose hook, because the build-log check needs the row text verbatim. The step held the line out of the commit until the archive step. Chart should word each fork without a passive verb. Filed as backlog entry 0000069.
- P0: the chart row "Claude Code reports no waiting state" assumed an answer. The step checked the binary and the session files and found the state. Chart should name the file to read for such a fork.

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
| Longest CI run (seconds) | 67 (run 46303118775) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| unclassified | unclassified | 3 | 0 |

Retrospective: plan/retrospectives/0000066-tui-piyo-and-waiting-2026-11-29.md
