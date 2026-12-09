# Build report - 0000110-clear-exited-sessions

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock |
|-------|--------|------|------------|
| P0 Discovery | 0 | primary | 1 minute |
| P1 Plan | 0 | primary | under 1 minute |
| P2 Implement | 0 | primary | 11 minutes |
| P3 Validate and Accept | 0 | primary | 1 minute |
| P4 Ship | 0 | primary | under 1 minute before the PR |

## Parallelism

No phase ran units in parallel. Each unit builds on the package the one before it changed, so the concurrency plan ran them in order.

## Self-corrections

None.

## Suggestions

- P2: `scripts/coverage-gate.sh` reads the coverage report from standard input. The agent ran it with no input, and it waited for 7 minutes. Run `go test -coverprofile=c.out ./... && go tool cover -func=c.out | scripts/coverage-gate.sh 80`.
- P2: a new `Backend` call on the first load changed the call list that an older test pinned. The test now expects `drop-old` before `sessions`.
- P0: the strict-mode hook asked for the session id in `plan/.orchestrator-ack` after the first write used a timestamp.

Postmortems: none
Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 85 (run 48232747889) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 3 | 0 |
| content | inline | 1 | 0 |

Retrospective: plan/retrospectives/0000110-clear-exited-sessions-2026-12-09.md
