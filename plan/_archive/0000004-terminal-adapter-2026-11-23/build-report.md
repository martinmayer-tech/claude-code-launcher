# Build report - 0000004-terminal-adapter

Run speed: standard.

| Phase | Tier | Agents | Wall clock (minutes) |
|-------|------|--------|----------------------|
| P0 Discovery | primary | 0 | 1 |
| P1 Plan | primary | 0 | 1 |
| P2 Implement | primary | 0 | 4 |
| P3 Validate | primary | 0 | 3 |
| P4 Ship | primary | 0 | 3 |

- Parallelism: none. U1 to U4 each depend on the one before.
- Self-corrections: 7, all avoidable. The prose check rejected passive voice and one long sentence in 5 documents. `gate-write` refused a relative path and the `product.yml` entry until the design listed it.
- Suggestion for P3: give the pack suite a time budget or a changed-files mode. It has 425 suites and did not finish. The step 1 retrospective records the same gap.
- Suggestion for ship: add `docs/component-registry.md` and `docs/dependency-graph.md` to the shared files that the queue resolves. Step 3 and this step both edited them, and the base merge conflicted.
- Postmortems: none
- Inherited failures: 7 suites fail on the base commit and on `HEAD`. They are `test-0000204-req-003-living-docs.sh`, `test-0000205-req-005-living-docs-and-counts.sh`, `test-0000378-req-001-version-files.sh`, `test-0000466-req-001-version-list-complete.sh`, `test-0000042-req-008-pack-prose.sh`, `test-0000160-req-004-brand-prose.sh`, and `test-0000042-req-009-pack-identifiers.sh`. They test the pack repo and not a product repo.
- Retrospective: plan/retrospectives/0000004-terminal-adapter-2026-11-23.md

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 32 (run 45096659793) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 3 | 0 |
| content | primary | 1 | 0 |
