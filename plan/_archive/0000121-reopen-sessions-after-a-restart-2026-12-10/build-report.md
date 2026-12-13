# Build report - 0000121-reopen-sessions-after-a-restart

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock |
|-------|--------|------|------------|
| P0 Discovery | 0 | primary | 3 minutes |
| P1 Plan | 0 | primary | under 1 minute |
| P2 Implement | 0 | primary | 11 minutes |
| P3 Validate and Accept | 0 | primary | 1 minute |
| P4 Ship | 0 | primary | 3729 minutes, nearly all of it the stop on CI and two merges of the initiative branch |

## Parallelism

No units ran in parallel. Each unit builds on the one before it.

## Self-corrections

- A reused tty made resume skip a marked session. A test with a tty that another window held would have prevented it.
- The reviewer found that close and resume left the flag set. A test of the flag after close would have prevented it.

## Deviations

- Step 4 landed on the initiative branch during the stop. The second merge renumbered ADR 0000044 to 0000045.
- The merge of the initiative branch moved two backlog entries to 0000126 and 0000127 after an id clash with 0000125.

## Suggestions

- P0: run `govulncheck ./...` on the initiative branch before step 1, so a stop on an inherited advisory comes first.
- P2: give the test-writer a prompt for identifiers that a reboot recycles, such as tty names.

Postmortems: plan/postmortems/2026-12-13-govulncheck-ci-stop-in-step-3.md, plan/postmortems/2026-12-13-reused-tty-rework-in-req-002.md
Inherited failures: `govulncheck ./...` failed on GO-2026-7038 at the base commit. The initiative branch fix (#98) cleared it, so no backlog entry follows.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 1 (REQ-002) | 2 | ok |
| `Blocked:` stops | 1 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 139 (run 49112358227) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 6 | 1 |
| content | inline | 3 | 0 |
| test | cheaper | 2 | 0 |

Retrospective: plan/retrospectives/0000121-reopen-sessions-after-a-restart-2026-12-13.md
