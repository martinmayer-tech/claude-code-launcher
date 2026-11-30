---
title: "Build Log - 0000079-tui-character-per-project"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000079-tui-character-per-project

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000079-tui-character-per-project` |
| Pipeline start | `2026-11-30T08:13:31Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-30T08:13:31Z` |
| End | `2026-11-30T08:16:25Z` |
| Wall clock | `3` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000076 step 3, titled "More animation for the TUI characters". Run mode autonomous (initiative). |

Run mode: autonomous (2026-11-30T08:13:31Z)

Run speed: standard (2026-11-30T08:13:31Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Version: last known 0.23.0, step bump minor (planned 0.24.0). The merge queue sets the released version.

Stale `plan/.feature-id`: it held 0000078-tui-project-actions from step 2. Step 3 overwrote it with 0000079-tui-character-per-project.

Queue: item step-3-more-animation names step 3. It changes the step scope from a character per project to more animation, bigger sprites, and more expressive poses. It overrides the `Cast` and `Animation` decision rows and the step 3 criterion row. The step wrote its content to `plan/backlog/0000074-tui-character-per-project/entry.md` and committed it (0eb2967).

Queue item step-3-more-animation: applied. The step pulls entry 0000074 into the brief and deletes its folder, as the chart row directs.

Migration pending: none applies. Resume detection lists no pending migration.

Track: full

Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run

Decision applied (initiative chart): A step breaks a command that someone may use

Decision applied (initiative chart): An inline unit has no `RED:` line

Decision applied (initiative chart): Ship order

Decision applied (initiative chart): Lint

Decision applied (initiative chart): A `Blocked:` line

Decision not applicable (initiative chart): Cast: the queue item step-3-more-animation replaces it. The step adds no character and no character per project.

Decision applied (initiative chart): Animation: each row animates on its own frame offset, and `ccl motion off` still stops every animation. The queue item keeps both.

Decision applied (initiative chart): TUI images

Decision applied (initiative chart): A glyph renders as a box in `freeze`

Decision applied (initiative chart): Choosing glyphs

P0 exchange (backlog): Q: Pull in entry 0000074? / A: The chart row for step 3 names it, so the step pulled it in and deleted its folder [source: draft-accepted (initiative)]

Scope Lock (happy path): The human opens `ccl` with running sessions. Each row blinks and bounces on its own offset, and the right pane shows the selected session's sprite [source: draft-accepted (initiative)]

Scope Lock (first-run path): With no session, the right pane shows no sprite [source: draft-accepted (initiative)]

Scope Lock (error path): A dizzy session shows the dizzy sprite. Below 24 rows or 80 columns, no sprite shows and the one-line faces stay [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): The TUI keeps no animation state across runs, and `ccl motion off` keeps every face on its first frame [source: draft-accepted (initiative)]

Scope Lock complete. All four scenario paths captured.

Complete: P0 (2026-11-30T08:16:25Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-30T08:17:13Z` |
| End | `2026-11-30T08:17:20Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Five requirements. No ADR applies. |

Complete: P1 (2026-11-30T08:17:20Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-30T08:19:07Z` |
| End | `2026-11-30T08:27:14Z` |
| Wall clock | `8` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | All units run inline, in turn. The units share one package, so no batch runs in parallel. |
- In progress: U-chars (2026-11-30T08:19:07Z)
- RED: U-chars (2026-11-30T08:19:43Z)
  - Detail: REQ-001, REQ-002, REQ-004: `src/tui/sprites_test.go` fails to build because `pose`, `actionLen`, `spriteH`, `fallAsleep`, and `wakeUp` do not exist
- In progress: U-model (2026-11-30T08:23:27Z)
- RED: U-model (2026-11-30T08:23:27Z)
  - Detail: REQ-002, REQ-003, REQ-005: `src/tui/animation_test.go` fails to build because `Model.burst`, `Model.trans`, and the sprite pane do not exist
- GREEN: U-chars (2026-11-30T08:24:16Z)
- Lint: U-chars: golangci-lint run, 0 issues (2026-11-30T08:24:16Z)
- Tests run: REQ-001, REQ-002, REQ-004: src/tui/sprites_test.go (2026-11-30T08:24:16Z)
- Done: U-chars (content, inline, none, 2026-11-30T08:24:16Z)
- GREEN: U-model (2026-11-30T08:24:16Z)
  - Detail: the happy Mochi burst replaces the blink flag. `BlinkInterval` rises from 3 to 8 seconds, because a burst lasts 2.8 seconds and the rows would otherwise never rest.
- Lint: U-model: golangci-lint run, 0 issues (2026-11-30T08:24:16Z)
- Tests run: REQ-002, REQ-003, REQ-005: src/tui/animation_test.go, src/tui/characters_test.go (2026-11-30T08:24:16Z)
- Done: U-model (content, inline, none, 2026-11-30T08:24:16Z)
- In progress: U-images (2026-11-30T08:26:03Z)
- RED: U-images (2026-11-30T08:26:03Z)
  - Detail: the unit writes images and test states. `TestCaptureStatesShowTheSprites` failed on the Hamu and Piyo states until the check matched their outlines.
- GREEN: U-images (2026-11-30T08:26:03Z)
  - Detail: 16 PNG images render with freeze v0.2.2 at 100 by 30 cells, and one at 100 by 23 that hides the sprite. The sprites use ASCII glyphs, because the freeze font draws `ᴗ` as a box. The one-line faces still hold `｡`, `ᴗ`, and `ω`, which the freeze font draws as boxes. The PR notes the gap.
- Lint: U-images: golangci-lint run, 0 issues (2026-11-30T08:26:03Z)
- Done: U-images (content, inline, none, 2026-11-30T08:26:03Z)
- In progress: U-docs (2026-11-30T08:26:03Z)
- RED: U-docs (2026-11-30T08:26:32Z)
  - Detail: the unit changes prose only. The living docs lacked the idle actions, the transitions, the sprite pane, and the new stamp.
- GREEN: U-docs (2026-11-30T08:26:32Z)
  - Detail: the docs hold the new wording and `prose-check` passes
- Lint: U-docs: golangci-lint run, 0 issues (2026-11-30T08:26:32Z)
- Done: U-docs (content, inline, none, 2026-11-30T08:26:32Z)
- Tests run: full suite: all packages passed, 0 failed, coverage 92.1% (2026-11-30T08:27:14Z)

Complete: P2 (2026-11-30T08:27:14Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-30T08:27:14Z` |
| End | `2026-11-30T08:28:29Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The docs edit pass ran on one subagent. The rest ran inline. |
- Tests run: full suite: clean clone passed, 0 failed, 0 new against the baseline (2026-11-30T08:28:29Z)
- Docs edit pass: 1 cycle, 3 edits in docs/user-guide.md, src/tui/docs/quirks.md, and src/tui/docs/interface-contract.md, prose-check exit 0 (2026-11-30T08:28:29Z)

Complete: P3 (2026-11-30T08:28:29Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-30T08:28:29Z` |
| End | `2026-11-30T08:28:46Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step. The PR comes before the archive, and the merge queue sets the version. The queue holds one item for step 3 and the step acted on it at P0. |


CI duration: 67s (run 46382176386, 2026-11-30T08:31:04Z)

Complete: P4 (2026-11-30T08:28:46Z)

---

## Summary

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `15` |
| Total agents spawned | `1` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `1` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | `none` |
