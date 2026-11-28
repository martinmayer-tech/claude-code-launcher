---
title: "Initiative: 0000041 - Projects and TUI"
summary: "Replaces the repo search and the hub with trusted projects, a per-project Remote Control setting, and an animated TUI."
status: "delivered"
---
# Initiative: 0000041 - Projects and TUI

**Goal:** Make `ccl` open only projects that the human added and that Claude Code trusts. Each project stores its own Remote Control setting. A TUI with animated kawaii characters replaces the hub as the way to control sessions.

**Branch:** initiative/0000041-projects-and-tui

**Status:** active

**Position:** 8

**Speed:** standard

**Step CI fixes:** allowed

**Concurrency:** 3

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails twice after its own fix attempt.
- A step meets a fork that no `## Decisions` row covers.
- Step 3 and step 5 each stop for the human to approve their destructive data change. Hard Limit 4 allows no pre-approval.

## Schema changes

**Unpredicted additive changes:** pre-approved

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | projects | New data store `~/Library/Application Support/ccl/projects/{name}/`, one folder per project, with a `path` file | additive |
| 2 | projects | New `remote-control` file in each project folder. A missing file means off. | additive |
| 2 | registry | New `remoteControl` field in each `sessions.json` entry | additive |
| 3 | repos | Remove the component and its data contract for `~/.ccl/repos.json` | destructive |
| 4 | none | none | none |
| 5 | hub | Remove the component and its data contract for the hub folder and `hub-health.json` | destructive |
| 5 | registry | Remove the `hub` field from `sessions.json` entries | destructive |
| 6 | none | none | none |
| 7 | projects | New `motion` setting file, outside any project folder | additive |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | `github.com/charmbracelet/bubbletea` v1.3.10 | library | The TUI model, update loop, and key events. MIT. |
| 4 | `github.com/charmbracelet/lipgloss` v1.1.0 | library | Colour, borders, and layout. MIT. |
| 4 | `github.com/charmbracelet/bubbles` v1.0.0 | library | List, table, and help widgets. MIT. |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | `github.com/charmbracelet/harmonica` v0.2.0 | library | Spring motion for the characters, used only if a frame list can't give the motion. MIT. |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1-7 | The P0 baseline would run the pack suite, which CI doesn't run | Run `go test ./...` and the repo's CI gates as the baseline. Skip the pack suite. | none |
| 1-7 | Two steps conflict on the same file | Keep both changes | none |
| 1-7 | A step breaks a command that someone may use | Accept it. Nobody uses `ccl` yet, so the step needs no migration or alias. Add a `Breaking:` line to the changelog. | none |
| 1 | Where the project config lives | A new `projects` component owns `~/Library/Application Support/ccl/projects/`. No file holds config for more than one project. | none |
| 1 | The trust check | Pass only when the folder's own `projects` entry in `~/.claude.json` has `hasTrustDialogAccepted: true`. A trusted parent doesn't count. | none |
| 1 | `~/.claude.json` is missing, or has no `projects` key or flag | Fail closed. Name the file and the key the check looked for. | none |
| 1 | The project name | Default to the folder's base name. `--name` sets another. An existing name fails the add. | none |
| 1 | `ccl project add` opens the first session, but the open fails | Keep the project config, report the open error, and exit non-zero | none |
| 1 | Docs and help text use the word "project" | Define a `ccl` project as a local folder that Claude Code trusts, apart from Projects in the Claude apps | none |
| 2 | How the setting changes | Add `ccl project set {name} remote-control on` and `off` | none |
| 2 | `ccl resume` of a session that ran with Remote Control | Follow the project's current setting, not the old session's | none |
| 3 | `ccl repos` has no source left | Remove the command. `ccl project list` replaces it. | none |
| 3 | `ccl open` and `ccl resume` get a name that no project has | Fail and name `ccl project add` | none |
| 3 | An old `~/.ccl/repos.json` exists | Nothing reads, reports, or deletes it. The human dropped the `ccl doctor` warning on 2026-11-28, because nobody else uses `ccl` yet. Remove the warning and its test. | none |
| 3 | Destructive schema change: `src/repos/docs/migrations/proposed-remove-repo-config.md` removes the `repos` component and its data contract | The human approved it on 2026-11-28. Set the proposal status to `approved (human, 2026-11-28)`, log a `Resolved:` line, and carry on. | none |
| 4 | Where the TUI code lives | A new `tui` component. It calls the same packages as the commands and owns no data. | none |
| 4 | How the TUI starts | `ccl` with no arguments, or `ccl tui`. `ccl --help` still prints help. | none |
| 4 | The TUI needs live status | Refresh the session list on a timer of 2 seconds | none |
| 4 | Distribution notices | Add a third-party licence file that lists each linked module and its licence | none |
| 5 | Old hub files from an earlier install | `ccl install` and `ccl uninstall` boot out the launchd job and delete its plist. They delete the hub folder, `hub-health.json`, and the supervisor log. | none |
| 5 | `close --all` and `snapshot` exclude the hub | Drop the exclusion | none |
| 5 | `ccl doctor` has hub checks | Remove them | none |
| 6 | When to remove an old launcher | When `ccl close` or `ccl list` finds that its session has ended. Keep a running session's launcher. | none |
| 6 | The `claude auth status` JSON lacks the expected field | Print the raw first line, as today, and pass the check | none |
| 7 | A kaomoji glyph draws at a different width in Terminal | Swap the glyph for one that keeps every frame at the same width | none |
| 7 | The timer cost | Run the tick only while a character animates. The idle blink fires every few seconds. | none |
| 7 | The motion setting | `--no-motion` and a `motion` setting show static faces and schedule no tick | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | With a fake `~/.claude.json`, `ccl project add` fails for a folder whose own entry isn't trusted, even when Claude Code trusts its parent | Deterministic with fakes | CI |
| 1 | `ccl project add` fails with the file and key named when `~/.claude.json` has no `projects` key | Deterministic with fakes | CI |
| 1 | After `ccl project add`, `ccl project list` shows the project in a new process | Deterministic with a temp data folder | CI |
| 2 | With the fake adapter, `ccl open` for a project with no `remote-control` file launches Claude Code without `--remote-control` | Deterministic | CI |
| 2 | After the setting turns on, the next `ccl open` passes `--remote-control` | Deterministic | CI |
| 3 | With a fake home that holds a git repo under `~/d` and no project config, `ccl open {repo}` fails and names `ccl project add` | Deterministic with fakes | CI |
| 3 | No code reads `~/.ccl/` | Deterministic, by a grep in a test | CI |
| 4 | A test drives the TUI model with key events and fakes, and the fake adapter receives the matching open and close calls | Deterministic | CI |
| 4 | `ccl` with no arguments opens the TUI, and `ccl --help` still prints help | Deterministic | CI |
| 5 | After `ccl install` on a Mac with the old hub, launchd finds no `com.ccl.hub-supervisor` job | Needs the real launchd | local |
| 5 | After the install, the data folder holds no `hub/` folder, no `hub-health.json`, and no supervisor log | Deterministic with a temp data folder | CI |
| 6 | With the fake adapter, a launcher whose session has ended is gone after the next `ccl list`, and a running session's launcher stays | Deterministic | CI |
| 6 | With a fake `claude` that prints the real JSON, the `claude-auth` detail reads `logged in with claude.ai` | Deterministic | CI |
| 7 | Tick messages give the expected frame sequence for each state | Deterministic | CI |
| 7 | With `--no-motion`, the model schedules no tick | Deterministic | CI |
| 7 | Every frame of a character has the same column width, as `go-runewidth` measures it | Deterministic | CI |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |
| 2 | no | The step changes code. |
| 3 | no | The step changes code. |
| 4 | no | The step changes code. |
| 5 | no | The step changes code. |
| 6 | no | The step changes code. |
| 7 | no | The step changes code. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000049-project-config | Project config and ccl project commands | 0000042 | minor | 0.13.0 | merged | projects | |
| 2 | 0000050-remote-control-setting | Remote Control as a per-project setting | 0000043 | minor | 0.14.0 | merged | projects | 1 |
| 3 | 0000051-remove-repo-search | Remove repos.json and the root search | 0000046 | minor | 0.15.0 | merged | projects | 2 |
| 4 | 0000052-session-tui | TUI to control sessions | 0000044 | minor | 0.16.0 | merged | tui | 3 |
| 5 | 0000053-remove-hub | Remove the hub | 0000045 | minor | 0.18.0 | merged | hub | 4 |
| 6 | 0000054-launcher-cleanup | Launcher cleanup and doctor auth detail | 0000047 | patch | 0.13.1 | merged | maintenance | |
| 7 | 0000055-tui-animated-characters | Animated kawaii characters in the TUI | 0000048 | minor | 0.17.0 | merged | tui | 4 |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 1 | #31 | tag v0.13.0 | 0.13.0 | 2026-11-27T02:19:41Z |
| 6 | #32 | tag v0.13.1 | 0.13.1 | 2026-11-27T02:21:47Z |
| 2 | #33 | tag v0.14.0 | 0.14.0 | 2026-11-27T02:33:12Z |
| 3 | #36 | tag v0.15.0 | 0.15.0 | 2026-11-28T13:01:04Z |
| 4 | #37 | tag v0.16.0 | 0.16.0 | 2026-11-28T13:21:25Z |
| 7 | #38 | tag v0.17.0 | 0.17.0 | 2026-11-28T13:39:23Z |
| 5 | #39 | tag v0.18.0 | 0.18.0 | 2026-11-28T16:36:21Z |
