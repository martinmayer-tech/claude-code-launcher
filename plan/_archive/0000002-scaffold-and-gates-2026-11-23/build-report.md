# Build report - 0000002-scaffold-and-gates

Run speed: standard.

| Phase | Tier | Agents | Wall clock (minutes) |
|-------|------|--------|----------------------|
| P0 Discovery | primary | 0 | 1 |
| P1 Plan | primary | 0 | 2 |
| P2 Implement | primary | 0 | 16 |
| P3 Validate | primary | 0 | 146 |
| P4 Ship | primary | 0 | 1 |

- Parallelism: none. U1, U2, and U4 had no shared file but ran in sequence to avoid subagent cost.
- Self-corrections: 3, all avoidable. A prose check rejected long sentences, `gate-write` ignored root files, and `errorlint` flagged an `==` on an error.
- Suggestion for P3: give the pack suite a time budget. It did not finish in 500 seconds.
- Postmortems: none
- Inherited failures: none recorded. A partial pack run showed `test-0000218-req-001-002-skill-owner-banner.sh` failing on AC-6.
- Retrospective: plan/retrospectives/0000002-scaffold-and-gates-2026-11-23.md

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
| content | primary | 1 | 0 |
