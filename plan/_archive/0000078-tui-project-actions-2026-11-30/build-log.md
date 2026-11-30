---
title: "Build Log - 0000078-tui-project-actions"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000078-tui-project-actions

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000078-tui-project-actions` |
| Pipeline start | `2026-11-30T07:47:45Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-30T07:47:45Z` |
| End | `2026-11-30T07:49:15Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000076 step 2. Run mode autonomous (initiative). |

Run mode: autonomous (2026-11-30T07:47:45Z)

Run speed: standard (2026-11-30T07:47:45Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Version: last known 0.22.0, step bump minor (planned 0.23.0). The merge queue sets the released version.

Stale `plan/.feature-id`: it held 0000077-project-add-config-only from step 1. Step 2 overwrote it with 0000078-tui-project-actions.

Queue: no item names step 2.

Migration pending: none applies. Resume detection lists no pending migration.

Track: full

Baseline: `go test ./...` on the base commit passed in every package. The chart skips the pack suite.

Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run

Decision applied (initiative chart): A step breaks a command that someone may use

Decision applied (initiative chart): An inline unit has no `RED:` line

Decision applied (initiative chart): Ship order

Decision applied (initiative chart): Lint

Decision applied (initiative chart): A `Blocked:` line

Decision applied (initiative chart): Layout

Decision applied (initiative chart): Project keys

Decision applied (initiative chart): Remove a project with running sessions

Decision applied (initiative chart): Rename

Decision applied (initiative chart): Filter and help

Decision applied (initiative chart): Mouse

Decision applied (initiative chart): TUI images

Decision applied (initiative chart): A glyph renders as a box in `freeze`

Decision not applicable (initiative chart): The `project add` success line: the row names step 1 only

Decision not applicable (initiative chart): Help and contract: the row names step 1 only

P0 exchange (backlog): Q: Pull in entry 0000073? / A: The chart row for step 2 names it, so the step pulled it in and deleted its folder [source: draft-accepted (initiative)]

Scope Lock (happy path): The human opens `ccl` and sees two panes. One key adds, renames, removes, or toggles Remote Control. The status line reports each result [source: draft-accepted (initiative)]

Scope Lock (first-run path): With no project, the left pane says so and `a` starts the add prompt [source: draft-accepted (initiative)]

Scope Lock (error path): A bad path, a bad name, an untrusted folder, or a taken name shows `error:` in the status line. Nothing changes [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): Each key writes through the `projects` store once, and the next refresh reloads the list. A quit mid-prompt writes nothing [source: draft-accepted (initiative)]

Scope Lock complete. All four scenario paths captured.

Complete: P0 (2026-11-30T07:49:15Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-30T07:49:54Z` |
| End | `2026-11-30T07:51:23Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Eight requirements. No ADR applies. |

Complete: P1 (2026-11-30T07:51:23Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-30T07:51:43Z` |
| End | `2026-11-30T08:03:28Z` |
| Wall clock | `12` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | All units run inline. Batch 1 ran U-store, then U-tui. The units share no files, but one session ran them in turn. U-images and U-docs ran in turn in batch 3. |
- In progress: U-store (2026-11-30T07:52:00Z)
- RED: U-store (2026-11-30T07:51:53Z)
  - Detail: REQ-005: TestReq005RenameMovesTheFolder, TestReq005RenameErrorsChangeNothing, TestReq005RenameToItselfFails fail to build because `Store.Rename` does not exist
- GREEN: U-store (2026-11-30T07:52:11Z)
- Lint: U-store: golangci-lint run, 0 issues (2026-11-30T07:52:11Z)
- Tests run: REQ-005: src/projects/store_test.go (2026-11-30T07:52:11Z)
- Done: U-store (content, inline, none, 2026-11-30T07:52:11Z)
- In progress: U-tui (2026-11-30T07:54:27Z)
- RED: U-tui (2026-11-30T07:54:27Z)
  - Detail: REQ-001 to REQ-004 and REQ-006 to REQ-008: `src/tui/projects_test.go` fails to build because `footerText`, `projectRowY`, and `sessionRowY` do not exist
- GREEN: U-tui (2026-11-30T07:58:35Z)
  - Detail: the prompt uses a small `field` type in `src/tui/field.go`. `charm.land/bubbles/v2/textinput` imports `github.com/atotto/clipboard`, a module that is not in `go.sum` and that the chart does not list. The design records the deviation.
- Lint: U-tui: golangci-lint run, 0 issues (2026-11-30T07:58:35Z)
- Tests run: REQ-001, REQ-002, REQ-003, REQ-004, REQ-006, REQ-007, REQ-008: src/tui/projects_test.go, src/tui/model_test.go (2026-11-30T07:58:35Z)
- Done: U-tui (content, inline, none, 2026-11-30T07:58:35Z)
- In progress: U-cli (2026-11-30T07:59:27Z)
- RED: U-cli (2026-11-30T07:59:27Z)
  - Detail: REQ-005: `src/cli/project_rename_test.go` fails to build because `tuiBackend` lacks `AddProject`, `RemoveProject`, `RenameProject`, and `SetRemoteControl`, and `ccl project rename` does not exist
- GREEN: U-cli (2026-11-30T07:59:47Z)
- Lint: U-cli: golangci-lint run, 0 issues (2026-11-30T07:59:47Z)
- Tests run: REQ-005: src/cli/project_rename_test.go, src/cli/help_test.go (2026-11-30T07:59:47Z)
- Done: U-cli (content, inline, none, 2026-11-30T07:59:47Z)
- Finding: the freeze font Monaco draws the kaomoji glyph '｡' as a box and shifts a border on a wide character. freeze loads no .ttc file. Monaco.ttf, SFNSMono.ttf, and Apple Symbols.ttf all draw it as a box. The captured text is right. The PR notes the gap. (2026-11-30T08:00:52Z)
- In progress: U-images (2026-11-30T08:01:27Z)
- RED: U-images (2026-11-30T08:01:27Z)
  - Detail: the unit writes images and no code. Its red check is that `plan/current/screenshots/` held no image of the new states before the unit ran
- GREEN: U-images (2026-11-30T08:01:27Z)
  - Detail: 8 PNG images render with freeze v0.2.2 at 100 by 30 cells: two-panes, stacked, add-path, add-name, rename, confirm-remove, filter, help
- Done: U-images (content, inline, none, 2026-11-30T08:01:27Z)
- In progress: U-docs (2026-11-30T08:02:49Z)
- RED: U-docs (2026-11-30T08:02:49Z)
  - Detail: the unit changes prose only. The red state is the diff against HEAD. The living docs lacked `rename`, the new keys, and the new `Last updated` stamp.
- GREEN: U-docs (2026-11-30T08:03:06Z)
  - Detail: the grep finds the new wording, `prose-check` diff exits 0, and `go test ./src/...` passes
- Lint: U-docs: golangci-lint run, 0 issues (2026-11-30T08:03:06Z)
- Tests run: full suite: all packages passed, 0 failed, coverage 91.8% (2026-11-30T08:03:08Z)
- Done: U-docs (content, inline, none, 2026-11-30T08:03:08Z)

Complete: P2 (2026-11-30T08:03:28Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-30T08:03:43Z` |
| End | `2026-11-30T08:05:40Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `1` |
| Notes | The docs edit pass ran on one subagent. The rest ran inline. |
- Tests run: full suite: clean clone passed, 0 failed, 0 new against the baseline (2026-11-30T08:05:33Z)
- Docs edit pass: 1 cycle, 1 edit in docs/component-registry.md, prose-check exit 0 (2026-11-30T08:05:33Z)

Complete: P3 (2026-11-30T08:05:40Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-30T08:05:44Z` |
| End | `2026-11-30T08:08:13Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step. The PR comes before the archive, and the merge queue sets the version. |

CI duration: 79s (run 46378895949, 2026-11-30T08:08:13Z)

Complete: P4 (2026-11-30T08:08:13Z)

---

## Summary

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `20` |
| Total agents spawned | `1` |
| Total MCP calls | `0` |
| Phases using parallelism | `1` |
| Primary tier agent calls | `1` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | `none` |
