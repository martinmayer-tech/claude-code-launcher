# Build report - 0000014-resume-session

Run speed: standard.

| Phase | Tier | Agents | Wall clock (minutes) |
|-------|------|--------|----------------------|
| P0 Discovery | primary | 0 | 2 |
| P1 Plan | primary | 0 | 2 |
| P2 Implement | primary | 0 | 6 |
| P3 Validate | primary | 0 | 1 |
| P4 Ship | primary | 0 | 1 |

- Parallelism: none. U1 to U4 each depend on the one before.
- Self-corrections: 9, all avoidable. The prose check rejected 6 commits for passive voice or long sentences. `gate-write` blocked a sentinel write and a stray file. `build-log-check.mjs` flagged two wall clocks and a RED line with no match.
- Suggestion for P0: name the step worktree root in the step prompt. The agent first wrote the sentinel to the main checkout by an absolute path, then removed it.
- Suggestion for P3: give the pack suite a time budget or a changed-files mode. It has 425 suites and runs for more than 10 minutes. The step 1 and step 2 retrospectives record the same gap.
- Postmortems: none
- Inherited failures: 7 suites fail on the base commit and on `HEAD`. They are `test-0000204-req-003-living-docs.sh`, `test-0000205-req-005-living-docs-and-counts.sh`, `test-0000378-req-001-version-files.sh`, `test-0000466-req-001-version-list-complete.sh`, `test-0000042-req-008-pack-prose.sh`, `test-0000160-req-004-brand-prose.sh`, and `test-0000042-req-009-pack-identifiers.sh`. They test the pack repo and not a product repo.
- Retrospective: plan/retrospectives/0000014-resume-session-2026-11-23.md

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 32 (run 45098382028) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 3 | 0 |
| content | primary | 1 | 0 |
