# Build report - 0000109-waiting-sessions-stand-out

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock |
|-------|--------|------|------------|
| P0 Discovery | 0 | primary | 1 minute |
| P1 Plan | 0 | primary | 1 minute |
| P2 Implement | 0 | primary | 7 minutes |
| P3 Validate and Accept | 0 | primary | 8 minutes |
| P4 Ship | 0 | primary | under 1 minute before the PR |

## Parallelism

No phase ran units in parallel. Each unit changes a package that the next unit builds on, so the concurrency plan ran them in order.

## Self-corrections

None.

## Suggestions

- P0: the chart fork "How a notification is sent" fails `prose-check` for passive voice, and `build-log-check.mjs` needs the fork text verbatim. The agent wrapped the line in an HTML comment. Pack backlog entry 0000705 already covers this.
- P2: a test that runs the model with motion on needs `scheduleAnim` and `scheduleBlink` stubbed. The first run stopped responding until the agent added the stubs.
- P3: `clean-clone-test.mjs` with no command starts the pack suite, which the chart skips. Pass `-- go test ./...`.

Postmortems: none
Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 176 (run 48229718783) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 4 | 0 |
| content | inline | 1 | 0 |
Retrospective: plan/retrospectives/0000109-waiting-sessions-stand-out-2026-12-09.md
