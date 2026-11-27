# Build report - 0000050-remote-control-setting

**Run speed:** standard

## Phases

| Phase | Agents spawned | Model tier | Wall clock (minutes) | Parallel batches |
|-------|----------------|-----------|----------------------|------------------|
| P0 Discovery | 0 | primary | 2 | 0 |
| P1 Plan | 0 | primary | 1 | 0 |
| P2 Implement | 0 | primary | 3 | 0 |
| P3 Validate and Accept | 0 | primary | 1 | 0 |
| P4 Ship | 0 | primary | 1 | 0 |

## Parallelism

The execution plan holds three batches. U-projects and U-launch could have run in one parallel batch. They ran in order inline in one session, because the units share one tree.

## Self-corrections

None. The prose check blocked four commits on a passive phrase or a long sentence. Each fix changed wording only, and no requirement code or test changed.

## Improvement suggestions

- P0: none.
- P1: run the prose check on a draft before the first commit, so the artifact files commit once.
- P2: write the failing test first for each unit. U-launch changed code and tests together and has no RED line.
- P3: none.
- P4: none.

Postmortems: none

Inherited failures: none

OS gap: local macos, CI macos

## Merge notes

- The PR conflicted with the initiative branch on `plan/backlog/index.md` after step 6 merged. The agent regenerated the index.
- `docs/adr/` holds two files numbered `0000023`: `0000023-projects-component-owns-project-config.md` and `0000023-prune-launchers-by-window-title.md`. Steps 1 and 6 each reserved the number. This step did not cause it and did not change either file.

## Workflow governance

| Metric | Value | Threshold | Result |
|--------|-------|-----------|--------|
| Rework loops per requirement (highest) | 0 | 2 | ok |
| `Blocked:` stops | 0 | 1 | ok |
| Mid-pipeline design changes | 0 | 1 | ok |
| Human corrections at gates | 0 | 2 | ok |
| Longest CI run (seconds) | 29 (run 45928695034) | 420 | ok |

Breaches: 0. The gate reports and does not block. Counts come from marker lines only.

## Dispatch by class and tier

| Class | Tier | Units | Rework |
|-------|------|-------|--------|
| code | primary | 3 | 0 |
| content | primary | 1 | 0 |
Retrospective: plan/retrospectives/0000050-remote-control-setting-2026-11-27.md
