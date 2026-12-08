# Build report - 0000100-copy-and-paste-in-the-tui

**Run speed:** standard

## Phases

| Phase | Agents | Tier | Wall clock | Notes |
|-------|--------|------|------------|-------|
| P0 Discovery | 0 | primary | 282 min | The step stopped for about 280 minutes on a key clash that no chart row covered. The human chose copy on select. |
| P1 Plan | 0 | primary | 1 min | Three requirements and ADR-0000040. |
| P2 Implement | 0 | primary | 12 min | Four inline units. |
| P3 Validate and Accept | 1 | primary | 2 min | The docs edit pass ran in one subagent and made one change. A pseudo terminal run checked paste and copy. |
| P4 Ship | 0 | primary | 1 min | PR #78. |

## Parallelism

One batch, in P3 (the docs edit pass beside the report writing). Every other phase ran in order, because each unit builds on the one before it.

## Self-corrections

- Three. Each was avoidable.
  - A direct `x/ansi` require failed `TestReq004GoModDirectRequiresAreApproved`. Reading `gates_test.go` before the design named the dependency would have caught it.
  - A press in the footer changed the pane focus and shifted the footer keys. A test over every view found it.
  - One test ran `Init` with the real refresh timer and took 100 seconds. The `noTick` helper avoids it.

## Suggestions

- P0: the chart needs a check of each added key against the keymap. Pack repo backlog entry 0000853 holds it.
- P1: list the approved direct requires when the design names a library.
- P4: stage `plan/current` changes and commit them before `git rm`.

Postmortems: plan/postmortems/2026-12-07-key-clash-stop-in-step-2.md
Inherited failures: none
## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 206 (run 47897295144) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | inline | 3 | 0 |
| content | inline | 1 | 0 |
Retrospective: plan/retrospectives/0000100-copy-and-paste-in-the-tui-2026-12-07.md
