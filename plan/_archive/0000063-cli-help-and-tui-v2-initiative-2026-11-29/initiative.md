---
title: "Initiative: 0000063 - CLI help and TUI v2"
summary: "Gives every ccl command standard help, removes the start-up terminal delay with Bubble Tea v2, and adds Piyo and a waiting state to the TUI."
status: "delivered"
---
# Initiative: 0000063 - CLI help and TUI v2

**Goal:** Every `ccl` command answers `--help` and states what it changes, so the window that `ccl project add` opens is no surprise. No `ccl` command waits on a terminal query at start-up. The TUI gains Piyo for `ccl update`, and a waiting state if Claude Code reports one.

**Branch:** initiative/0000063-cli-help-and-tui-v2

**Status:** delivered

**Position:** 4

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
| 3 | registry | Add a `waiting` value to the session status in `sessions.json`, only if Claude Code reports a waiting state | additive |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | none | none | none |
| 2 | `charm.land/bubbletea/v2` | library | Replaces `bubbletea` v1, whose package `init` queries the terminal colour in every command |
| 2 | `charm.land/lipgloss/v2` | library | The v2 styles that Bubble Tea v2 uses |
| 2 | `charm.land/bubbles/v2` | library | The v2 list and key helpers that Bubble Tea v2 uses |
| 2-3 | `freeze` (charmbracelet) | library | A dev tool, not linked into `ccl`. It renders captured TUI frames to PNG images for the PR. |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1-3 | The P0 baseline would run the pack suite, which CI doesn't run | Run `go test ./...` and the repo's CI gates as the baseline. Skip the pack suite. | none |
| 1-3 | A step breaks a command that someone may use | Accept it. Nobody else uses `ccl` yet, so the step needs no migration or alias. Add a `Breaking:` line to the changelog. | none |
| 1-3 | An inline unit has no `RED:` line | Log a `RED:` line with the failing test before each unit's code, and a `GREEN:` line after. Write each `Done:` line as `({class}, {tier}, {effort}, {timestamp})`. | none |
| 1-3 | Ship order | Archive `plan/current/`, write the build report and the run retrospective, and push them before writing `ready` | none |
| 1-3 | Lint | Run `golangci-lint run` before each unit commit | none |
| 1 | Help layout | Follow `git` and `gh`. `ccl`, `ccl --help`, `ccl -h`, and `ccl help` print the command list. `ccl {command} --help`, `-h`, and `ccl help {command}` print a page with a usage line, a description, each flag, and one or two examples. Help goes to stdout and exits 0. | none |
| 1 | A help flag among other arguments | Show help and run nothing. `ccl project add . --help` opens no window. | none |
| 1 | Side effects on each page | State what the command changes. For `project add` and `open`, name the new Terminal window. For `close`, `update`, `restart`, `snapshot`, and `uninstall`, name the windows they close or change. | none |
| 1 | A usage error | Print one short message and `Run 'ccl {command} --help'` to stderr, and exit 2 | none |
| 1 | `ccl project` with no subcommand | Print the `project` help page and exit 0 | none |
| 2 | Bubble Tea v2 still queries the terminal at start-up | Fall back to a second binary, `ccl-tui`, that `ccl tui` starts. `ccl install` places and signs it beside `ccl`. May also change `src/install`. | none |
| 2 | v2 changes how the TUI looks | Match the step 4 look. Capture images before and after the change, and compare them in the PR. | none |
| 2 | The v2 API breaks the model tests | Port the tests to the v2 API. Keep every assertion. | none |
| 2-3 | `freeze` is not installed | Run the exact command `brew install charmbracelet/tap/freeze` | none |
| 2-3 | The `brew` install of `freeze` fails | Use `freeze` v0.2.2 from `~/go/bin/freeze`. The coordinator built it with `go install github.com/charmbracelet/freeze@v0.2.2` on 2026-11-29, as the human approved. If a kaomoji glyph renders as a box, pass a `--font.family` that holds it, or note the gap in the PR. | none |
| 2-3 | TUI images | Render each TUI state at 100 by 30 cells to PNG with `freeze`. Save the images in `screenshots/` of the run archive, and show them in the PR body with links to the files. | none |
| 2-3 | Window capture fails | Render captured frames with `freeze`. No process on this Mac holds Screen Recording permission. | none |
| 3 | Claude Code reports no waiting state | Ship Piyo and the update key only. Keep backlog entry 0000061 open for the waiting state, with the finding. | none |
| 3 | The update key | Bind `u`. Ask for confirmation in the status line, as close does, because `ccl update` closes and reopens every session. | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 2 | `ccl --help` and `ccl project list` finish in under 0.5 seconds in a pseudo terminal that doesn't answer | 5.02 seconds for each command, over 3 runs each. Nearly all of it is the OSC 11 colour query that `bubbletea` v1 sends in its package `init` and its 5-second timeout. | A Python `pty` timing run on 2026-11-29 against v0.18.0 |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | Every registered command answers `--help`, `-h`, and `help {command}` with exit 0 and runs nothing | No noise. A table test covers every command in the registry, so a new command joins the test. | local |
| 1 | The `project add` help page names the new Terminal window | No noise | local |
| 2 | `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal | Runs vary by under 0.01 seconds. The margin from about 0.01 to 0.5 seconds covers that noise. | local |
| 2 | The TUI images before and after v2 show the same layout | Rendering is deterministic at a fixed size | local |
| 3 | A model test sends the update key and its confirmation, sees the fake backend receive `Update`, and sees the Piyo frames in sequence | No noise | local |
| 3 | Every Piyo frame has one column width, as `go-runewidth` measures it | No noise | local |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |
| 2 | no | The step changes code and dependencies. |
| 3 | no | The step changes code. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000064-standard-cli-help | Standard help for every ccl command | 0000062 | minor | 0.19.0 | merged | cli | |
| 2 | 0000065-tui-bubbletea-v2 | TUI on Bubble Tea v2 with no start-up delay | 0000060 | minor | 0.20.0 | merged | cli | 1 |
| 3 | 0000066-tui-piyo-and-waiting | Piyo and a waiting state in the TUI | 0000061 | minor | 0.21.0 | merged | cli | 2 |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 1 | #46 | tag v0.19.0 | 0.19.0 | 2026-11-29T16:22:19Z |
| 2 | #48 | tag v0.20.0 | 0.20.0 | 2026-11-29T19:36:08Z |
| 3 | #49 | tag v0.21.0 | 0.21.0 | 2026-11-29T19:54:32Z |
