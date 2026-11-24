# Build report - 0000006-session-registry

Run speed: standard.

| Phase | Tier | Agents | Wall clock (minutes) |
|-------|------|--------|----------------------|
| P0 Discovery | primary | 0 | 1 |
| P1 Plan | primary | 0 | 1 |
| P2 Implement | primary | 0 | 3 |
| P3 Validate | primary | 0 | 1 |
| P4 Ship | primary | 0 | 1 |

- Parallelism: none. U1, U2, and U3 share one package and ran in sequence.
- Self-corrections: 0. Three commits failed the prose check on long or passive sentences, and the agent shortened them. The security review also led to one hardening fix, logged as `Hardening:`.
- Suggestion for P0: write the sentinel and build-log files with absolute paths inside the worktree. The first two writes landed in the main checkout and the agent removed them.
- Postmortems: none
- Inherited failures: none. The repo has no pack suite, and the Go suite passed on the base commit.
## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 29 (run 45096059041) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | primary | 1 | 0 |
- Retrospective: plan/retrospectives/0000006-session-registry-2026-11-23.md
