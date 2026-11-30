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
| End | `{{filled when the phase completes}}` |
| Wall clock | `{{filled when the phase completes}}` |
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

