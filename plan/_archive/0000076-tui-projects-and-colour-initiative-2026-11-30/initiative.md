---
title: "Initiative: 0000076 - TUI projects and colour"
summary: "Makes ccl project add save config only, adds project actions and a two-pane layout to the TUI, gives each project its own character, and adds colour."
status: "delivered"
---
# Initiative: 0000076 - TUI projects and colour

**Goal:** `ccl project add` saves config and opens no window. The TUI lets the human select a project and act on it without the CLI. Each project shows its own character, and the TUI uses one colourful palette.

**Branch:** initiative/0000076-tui-projects-and-colour

**Status:** delivered

**Position:** 5

**Speed:** standard

**Step CI fixes:** allowed

**Concurrency:** 1

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails twice after its own fix attempt.
- A step meets a fork that no `## Decisions` row covers.
- A step needs a destructive data change. Hard Limit 4 allows no pre-approval.

## Schema changes

**Unpredicted additive changes:** stop

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 2 | `charm.land/bubbles/v2` `textinput` | library | The path and name prompts. The module is already a dependency. |
| 2-4 | `freeze` v0.2.2 at `~/go/bin/freeze` | library | A dev tool, not linked into `ccl`. It renders captured TUI frames to PNG images for the PR. |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1-4 | The P0 baseline would run the pack suite, which CI doesn't run | Run `go test ./...` and the repo's CI gates as the baseline. Skip the pack suite. | none |
| 1-4 | A step breaks a command that someone may use | Accept it. Nobody else uses `ccl` yet, so the step needs no migration or alias. Add a `Breaking:` line to the changelog. | none |
| 1-4 | An inline unit has no `RED:` line | Log a `RED:` line with the failing test before each unit's code, and a `GREEN:` line after. Write each `Done:` line as `({class}, {tier}, {effort}, {timestamp})`. | none |
| 1-4 | Ship order | Archive `plan/current/`, write the build report and the run retrospective, and push them before writing `ready` | none |
| 1-4 | Lint | Run `golangci-lint run` before each unit commit, and log a `Lint:` line with the result | none |
| 1-4 | A `Blocked:` line | Leave it in the build log. Only a `Resolved:` line ends a stop. Never edit or reword a `Blocked:` line. | none |
| 1 | The `project add` success line | Print `Added project {name} ({path}). Run 'ccl open {name}' to start a session.` and exit 0 | none |
| 1 | Help and contract | Drop the window from the `project add` page, the `project` page, and the `ccl --help` line. Update `src/projects/docs/interface-contract.md`. | none |
| 2 | Layout | Two panes. The left pane lists projects with a session count. The right pane shows the selected project's folder, Remote Control setting, and sessions. Below 80 columns, stack the panes. | none |
| 2 | Project keys | `enter` and `o` open a session. `r` resumes. `a` adds from a path prompt, then a name prompt filled from the folder name. `d` removes after `y`. `e` renames. `t` toggles Remote Control. | none |
| 2 | Remove a project with running sessions | Remove the project and leave its sessions running. Say so in the confirmation. | none |
| 2 | Rename | Rename in place through the `projects` component. If it has no rename call, add one. The `cli` gains `ccl project rename {old} {new}`. | none |
| 2 | Filter and help | `/` filters projects by name as the human types, and `esc` clears it. `?` shows the full help. The footer shows only the focused pane's keys. | none |
| 2 | Mouse | A click selects a row and focuses its pane. The wheel scrolls. | none |
| 3 | Cast | Keep the existing characters and add none. The human changed this row on 2026-11-30, through queue item `step-3-more-animation`. | none |
| 3 | Animation | Give each character longer loops, idle actions, status transitions, and a sprite of 4 to 6 lines in the right pane. Each row animates on its own frame offset. `ccl motion off` still stops every animation. | none |
| 4 | Background colour | Ask for it only after the TUI starts, through Bubble Tea v2. No package `init` may query the terminal. | none |
| 4 | `NO_COLOR` | If the environment holds `NO_COLOR`, draw no colour and keep the layout | none |
| 2-4 | TUI images | Render each new TUI state at 100 by 30 cells to PNG with `~/go/bin/freeze`. Save the images in `screenshots/` of the run archive, and show them in the PR body with links to the files. | none |
| 2-4 | A glyph renders as a box in `freeze` | Pass a `--font.file` from `/System/Library/Fonts/` that holds the glyph. If no font holds it, note the gap in the PR. | none |
| 3-4 | Choosing glyphs | Prefer glyphs that both Terminal and the `freeze` font draw at the width that `go-runewidth` measures | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | `ccl project add` opens no window | It opens one window for each add. On 2026-11-30, adding 14 projects opened windows 2037 to 2063. | The human's run of 14 adds on 2026-11-30 |
| 4 | `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal | 0.00 to 0.01 seconds on v0.21.0 | A Python `pty` timing run on 2026-11-30 |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | A test runs `project add` with a fake session backend and sees no `Open` call | No noise | local |
| 2 | A model test covers each project key, the filter, and the help view with a fake backend | No noise | local |
| 3 | Every frame has the width of its first frame, and a status change plays its transition frames in order | No noise | local |
| 4 | With `NO_COLOR` set, the TUI output holds no colour codes | No noise | local |
| 4 | `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal | Runs vary by under 0.01 seconds | local |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |
| 2 | no | The step changes code. |
| 3 | no | The step changes code. |
| 4 | no | The step changes code. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000077-project-add-config-only | Project add saves config only | 0000072 | minor | 0.22.0 | merged | cli | |
| 2 | 0000078-tui-project-actions | Project actions and two panes in the TUI | 0000073 | minor | 0.23.0 | merged | tui | 1 |
| 3 | 0000079-tui-character-per-project | More animation for the TUI characters | 0000074 | minor | 0.24.0 | merged | tui | 2 |
| 4 | 0000080-colourful-tui | A more colourful TUI | 0000075 | minor | 0.25.0 | merged | tui | 3 |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 1 | #56 | tag v0.22.0 | 0.22.0 | 2026-11-30T07:44:33Z |
| 2 | #57 | tag v0.23.0 | 0.23.0 | 2026-11-30T08:10:49Z |
| 3 | #58 | tag v0.24.0 | 0.24.0 | 2026-11-30T08:42:45Z |
| 4 | #60 | tag v0.25.0 | 0.25.0 | 2026-11-30T09:05:37Z |
