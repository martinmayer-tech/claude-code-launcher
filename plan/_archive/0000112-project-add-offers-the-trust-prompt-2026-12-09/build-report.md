# Build report - 0000112-project-add-offers-the-trust-prompt

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock |
|-------|--------|------|------------|
| P0 Discovery | 0 | primary | 1 minute |
| P1 Plan | 0 | primary | under 1 minute |
| P2 Implement | 0 | primary | 3 minutes |
| P3 Validate and Accept | 0 | primary | under 1 minute |
| P4 Ship | 0 | primary | under 1 minute before the PR |

## Parallelism

No phase ran units in parallel. Each unit builds on the package the one before it changed, so the concurrency plan ran them in order.

## Self-corrections

None. Each unit passed its tests and lint on the first full run after the code landed.

## Suggestions

- P0: `prose-check` rejects the build-log line for a fork whose text reads as passive voice, as in `How the trust prompt is offered`. `build-log-check.mjs` needs that exact text. The agent put the line in a code fence. Pack backlog entry 0000705 tracks it.
- P1: run `prose-check.mjs check --files {file}` before each commit of a plan artifact. Four commits failed the hook on one sentence each.

Postmortems: none
Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 163 (run 48237273317) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 2 | 0 |
| content | inline | 1 | 0 |

Retrospective: plan/retrospectives/0000112-project-add-offers-the-trust-prompt-2026-12-09.md
