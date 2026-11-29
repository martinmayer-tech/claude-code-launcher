# Build report - 0000065-tui-bubbletea-v2

Run speed: standard.

| Phase | Agents | Tier | Wall clock | Parallel batches |
|-------|--------|------|------------|------------------|
| P0 Discovery | 0 | primary | 1 min | 0 |
| P1 Plan | 0 | primary | 0 min | 0 |
| P2 Implement | 0 | primary | 7 min | 0 |
| P3 Validate and Accept | 0 | primary | 173 min | 0 |
| P4 Ship | 0 | primary | 5 min | 0 |

P3 includes about 169 minutes of waiting at the `freeze` stop.

## Parallelism

None. The agent ran each unit inline. The tui unit depends on the before-capture unit, and the docs unit depends on the tui unit.

## Self-corrections

- 0.

## Improvement suggestions

- P0: test each pre-approved install command on the host when the chart is written, and name a fallback. `brew install` of `freeze` failed and held the step for 2 hours 49 minutes.
- P4: a Decisions row that holds a passive verb breaks the prose hook, because the build-log check needs the row text verbatim. Keep the log line out of the commit until the archive step.

## Postmortems

- `plan/postmortems/2026-11-29-freeze-install-stop-in-step-2.md`

## Inherited failures

Inherited failures: none

## Workflow governance

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 1 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 165 (run 46301156849) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| unclassified | unclassified | 3 | 0 |
## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 1 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 165 (run 46301156849) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| unclassified | unclassified | 3 | 0 |
