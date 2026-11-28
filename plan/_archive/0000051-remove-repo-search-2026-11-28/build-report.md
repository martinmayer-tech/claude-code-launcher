# Build report - 0000051-remove-repo-search

**Run speed:** standard

## Phases

| Phase | Agents | Model tier | Wall clock (minutes) |
|-------|--------|-----------|----------------------|
| P0 Discovery | 0 | primary | 2 |
| P1 Plan | 0 | primary | not recorded |
| P2 Implement | 0 | primary | 1958 |
| P3 Validate and Accept | 0 | primary | 2 |
| P4 Ship | 0 | primary | see the build log |

The P2 wall clock includes the wait for the human to approve the destructive change.

## Parallelism

None. The three P2 units share one package tree, so they ran in order and inline.

## Self-corrections

- U-cli and U-docs logged `Done:` with no RED or GREEN line. The agent added late lines from real runs. The miss was avoidable, because the unit flow asks for a test first.

## Improvement suggestions

- P2: run the rule 7 check when a unit logs `Done:`. Backlog entry 0000059 files it.

## Postmortems

- `plan/postmortems/2026-11-28-destructive-schema-stop-in-step-3.md`
- `plan/postmortems/2026-11-28-unit-done-without-red-in-step-3.md`

## Inherited failures

Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 1 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 36 (run 46147257356) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| content | inline | 3 | 0 |
Retrospective: plan/retrospectives/0000051-remove-repo-search-2026-11-28.md
