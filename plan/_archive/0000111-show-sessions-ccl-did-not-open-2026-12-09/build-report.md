# Build report - 0000111-show-sessions-ccl-did-not-open

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock |
|-------|--------|------|------------|
| P0 Discovery | 0 | primary | 2 minutes |
| P1 Plan | 0 | primary | under 1 minute |
| P2 Implement | 0 | primary | 6 minutes |
| P3 Validate and Accept | 0 | primary | under 1 minute |
| P4 Ship | 0 | primary | under 1 minute before the PR |

## Parallelism

No phase ran units in parallel. Each unit builds on the package the one before it changed, so the concurrency plan ran them in order.

## Self-corrections

- P2: the `u1` test run failed once, because a `pid` of 0 passed the decoder. The decoder now rejects a non-positive `pid`. The cause was avoidable with a test for the bad value before the code.
- P2: the `u2` commit logged 0 lint issues while one `gocritic` finding stayed. The next commit fixed it, and a `Note:` line records the correction.

## Suggestions

- P0: `prose-check` rejects the build-log line for a fork whose text reads as passive voice, as in `Where the session files are read`. `build-log-check.mjs` needs that exact text. The agent put the line in a code fence. Pack backlog entry 0000705 tracks it.
- P2: the pre-commit prose hook checks a build-log line after the log lines were written, so a long `Note:` line failed the commit. Write short lines.
- P2: a guard hook blocks `git add` with a variable. Use literal paths in every `git add` of the ship phase.

Postmortems: none
Inherited failures: none

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 107 (run 48235190115) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 3 | 0 |
| content | inline | 1 | 0 |

Retrospective: plan/retrospectives/0000111-show-sessions-ccl-did-not-open-2026-12-09.md
