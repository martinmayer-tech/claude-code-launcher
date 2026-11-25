# Build report - 0000032-terminal-adapter-real-terminal

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock |
|-------|--------|------|-----------|
| P0 Discovery | 0 | primary | 3 minutes |
| P1 Plan | 0 | primary | 1 minute |
| P2 Implement | 0 | primary | 19 minutes |
| P3 Validate and Accept | 0 | primary | 0 minutes recorded. The checks began about 07:38. |
| P4 Ship | 0 | primary | 1 minute |

## Parallelism

None used. The agent ran units U1 to U3 inline because each unit is a small edit. The pack suite ran in the background for the baseline.

## Self-corrections

0 recorded cycles. The agent fixed 4 prose-check findings and one missing import before commits. All were avoidable with a prose pass before the commit.

## Suggestions

- P0: the baseline run of the pack suite takes about 2 hours and CI does not run it. Record a faster baseline command for this repo.
- P3: add `govulncheck` to the local tools.
- P3: the build-log Start for a phase should come from the clock at phase start. The P3 block was logged late.

## Postmortems

Postmortems: none

## Inherited failures

- `test-0000031-req-001-rename.sh`: product id check. Offer a backlog entry.
- `test-0000378-req-001-version-files.sh`: version files list.
- `test-0000378-req-002-003-merge-queue.sh`: merge queue version.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 34 (run 45570350635) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

No dispatched units.
Retrospective: plan/retrospectives/0000032-terminal-adapter-real-terminal-2026-11-25.md
