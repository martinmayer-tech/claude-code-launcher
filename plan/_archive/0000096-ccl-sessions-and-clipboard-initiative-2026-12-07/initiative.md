---
title: "Initiative: 0000096 - ccl sessions and clipboard"
summary: "Matches registry sessions by session id, adds copy and paste to the TUI, and fixes a stale docs link."
status: "delivered"
---
# Initiative: 0000096 - ccl sessions and clipboard

**Goal:** the registry shows a session as running only when its own `claude` process runs, and the old `hub` entry is gone. The TUI prompts take pasted text, and a key copies a project path or a session id. The projects proposal holds no stale link.

**Branch:** initiative/0000096-ccl-sessions-and-clipboard

**Status:** delivered

**Position:** 4

**Speed:** standard

**Step CI fixes:** stop

**Concurrency:** 3

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails.
- A step meets a fork that no `## Decisions` row covers.
- A step needs a destructive data change. Hard Limit 4 allows no pre-approval.

## Schema changes

**Unpredicted additive changes:** stop

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1-3 | The P0 baseline would run the pack suite, which CI doesn't run | Run `go test ./...` and the repo's CI gates as the baseline. Skip the pack suite. | none |
| 1-3 | An inline unit has no `RED:` line | Log a `RED:` line with the failing test before each unit's code, and a `GREEN:` line after. Write each `Done:` line as `({class}, {tier}, {effort}, {timestamp})`. | none |
| 1-3 | Ship order | Archive `plan/current/`, write the build report and the run retrospective, and push them before writing `ready` | none |
| 1-3 | Lint | Run `golangci-lint run` before each unit commit, and log a `Lint:` line with the result | none |
| 1-3 | A `Blocked:` line | Leave it in the build log. Only a `Resolved:` line ends a stop. Never edit or reword a `Blocked:` line. | none |
| 1-3 | A step finds a pack gap | File it as an uncommitted entry in `~/d/ravintio/zero` with `ravintio-file-backlog`. File `ccl` gaps in this repo. | none |
| 1 | How an entry counts as running | A `claude` command line on the entry's tty must hold the entry's session id. If the tty holds `claude` with another id, the entry reads `exited`. | none |
| 1 | An entry with no session id | Keep the current rule for it: any `claude` command line on its tty counts | none |
| 1 | Where the `hub` entry goes | `ccl install` calls `Registry.Remove` for an entry whose repo path is the old hub folder under `~/Library/Application Support/ccl/hub`, next to the other legacy hub cleanup in `src/install/legacy.go`. The `registry` component keeps ownership of the file. | none |
| 1 | The `hub` cleanup needs a registry function that does not exist | Add it in `src/registry` with its test and docs | none |
| 2 | How a paste reaches a prompt | Cmd+V pastes. Handle the Bubble Tea v2 paste event and insert its text at the field cursor. Drop newlines from pasted text. Outside a prompt, the TUI ignores a paste. | none |
| 2 | A paste event does not reach a prompt in Terminal.app | Also bind `ctrl+v` in a prompt to read the clipboard through the `Backend` with `pbpaste` | none |
| 2 | How text gets copied | Copy on select, as in the Claude Code TUI. A left-button drag selects any text the screen shows, in every view, pane, prompt, footer, and help screen. The selection shows in reverse video and may span lines. On release, the TUI copies the selected text through the `Backend` clipboard method. A message `{n} characters copied` pops up with the count of copied characters. A click with no drag still selects a row. No key copies text, and `c` keeps closing a session. | none |
| 2 | How the clipboard gets written | Add a clipboard method to the `Backend` interface. The `cli` backend runs `/usr/bin/pbcopy`, and `/usr/bin/pbpaste` for a read. Both ship with macOS, so neither is a new dependency. The `tui` component runs no process itself. | none |
| 3 | The link target | Point the link on line 18 of `src/projects/docs/migrations/proposed-projects-root-setting.md` at `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md` | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | A stale entry on a reused tty reads `exited` | `claude-code-launcher` on `/dev/ttys004` reads `running` while `app-2` runs there. `hub` on `/dev/ttys001` reads `running` with its folder gone. | `ccl list --json` and `sessions.json` on v0.27.1, 2026-12-07 12:51 |
| 2 | A Cmd+V paste fills a prompt | The model handles no paste event | `src/tui/model.go` on v0.27.1 |
| 3 | No `src` file cites `plan/current-initiative` | One match, line 18 of the projects proposal | `grep -rn "plan/current-initiative" src` on 2026-12-07 |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | A test gives two entries one tty, with `claude --session-id {b}` on it. The entry with id `b` reads `running` and the other reads `exited`. | No noise | local |
| 1 | A test runs the install cleanup on a registry with a `hub` entry, and the entry is gone after it | No noise | local |
| 2 | A test sends a paste event to each prompt and sees the text in the field | No noise | local |
| 2 | A test sends a mouse press, motion, and release over text in each view, and the fake backend receives exactly the text under the selection | No noise | local |
| 2 | A test sends a click with no motion, and the row selection moves with no clipboard write | No noise | local |
| 3 | `grep -rn "plan/current-initiative" src` finds no match | No noise | local |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |
| 2 | no | The step changes code. |
| 3 | yes | The step changes one docs link, with the exact target in `## Decisions`. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000099-sessions-match-by-session-id | Sessions match by session id | 0000097 | patch | 0.27.3 | merged | cli | |
| 2 | 0000100-copy-and-paste-in-the-tui | Copy and paste in the TUI | 0000098 | minor | 0.28.0 | merged | cli | |
| 3 | 0000101-fix-the-stale-chart-link | Fix the stale chart link in the projects proposal | 0000095 | patch | 0.27.2 | merged | docs | |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 3 | #76 | tag v0.27.2 | 0.27.2 | 2026-12-07T13:41:14Z |
| 1 | #77 | tag v0.27.3 | 0.27.3 | 2026-12-07T13:58:59Z |
| 2 | #78 | tag v0.28.0 | 0.28.0 | 2026-12-07T19:11:56Z |
