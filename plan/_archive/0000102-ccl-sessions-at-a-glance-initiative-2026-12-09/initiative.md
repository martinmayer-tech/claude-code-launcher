---
title: "Initiative: 0000102 - ccl sessions at a glance"
summary: "Brings a live session forward, flags waiting sessions, clears exited ones, shows sessions ccl did not open, and helps a project add pass the trust check."
status: "delivered"
---
# Initiative: 0000102 - ccl sessions at a glance

**Goal:** the human reaches any live session from the TUI in one key press and sees at once which sessions wait. The session list holds only sessions that matter, including ones `ccl` did not open. Adding an untrusted folder leads the human through the trust prompt.

**Branch:** initiative/0000102-ccl-sessions-at-a-glance

**Status:** delivered

**Position:** 6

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
| 2 | projects | A `notify` file in the ccl settings folder, next to the `motion` file. `off` means off, and a missing file or any other text means on. | additive |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1-5 | The P0 baseline would run the pack suite, which CI doesn't run | Run `go test ./...` and the repo's CI gates as the baseline. Skip the pack suite. | none |
| 1-5 | An inline unit has no `RED:` line | Log a `RED:` line with the failing test before each unit's code, and a `GREEN:` line after. Write each `Done:` line as `({class}, {tier}, {effort}, {timestamp})`. | none |
| 1-5 | Ship order | Archive `plan/current/`, write the build report and the run retrospective, and push them before writing `ready` | none |
| 1-5 | Lint | Run `golangci-lint run` before each unit commit, and log a `Lint:` line with the result | none |
| 1-5 | A `Blocked:` line | Leave it in the build log. Only a `Resolved:` line ends a stop. Never edit or reword a `Blocked:` line. | none |
| 1-5 | The form of a `Resolved:` line | Start the line with `Resolved:`, with no time or prefix in front. The driver reads only that form (Zero 0000854). | none |
| 1-5 | `git rm -r plan/current` refuses on staged changes at archive time | Commit the staged changes first, then run the archive again. Use literal paths, never a shell variable, in `git add`. | none |
| 1-5 | A step finds a pack gap | File it as an uncommitted entry in `~/d/ravintio/zero` with `ravintio-file-backlog`. File `ccl` gaps in this repo. | none |
| 1-5 | A key the step adds | Use only the keys this chart names. Before P1, check each against `src/tui/keys.go`. If a named key clashes, stop. | none |
| 1-5 | The TUI needs a process run, such as `osascript` | Add a method to the `Backend` interface. The `cli` backend runs the process, and the `tui` component runs none itself. | none |
| 1 | What `enter` does in the sessions pane | On a `running` or `waiting` session, bring its Terminal window to the front and make Terminal the active app. On any other session, show a status line that names `r` to resume. `o` keeps opening a new session in both panes. `enter` in the projects pane keeps opening a session. | none |
| 1 | How a window comes to the front | Add `Focus(ctx, Window)` to the `terminal` interface and its fake. The AppleScript finds the window by id, as `Close` does, sets its index to 1, and activates Terminal. A missing window returns an error, and the TUI shows it in the status line. | none |
| 1 | A click on a session row | A click selects the row, as now. It brings no window forward. | none |
| 2 | Where waiting shows | A project row with a waiting session shows a marker and the count of waiting sessions. The footer shows `{n} waiting` when the total is above 0. | none |
| 2 | When a notification fires | While the TUI runs, a session that changes to `waiting` sends one notification that names the session and its project. The first load sends none, and a session that stays `waiting` sends no second one. | none |
| 2 | How a notification is sent | The `cli` backend runs `/usr/bin/osascript` with `display notification`. The title and text pass as `on run argv` arguments, never inside the script source. | none |
| 2 | The `notify` setting | The `projects` component owns the `notify` file, as it owns `motion`. `ccl notify` prints the state, and `ccl notify on` and `ccl notify off` set it. It mirrors `ccl motion` and its help page. | none |
| 3 | What prune removes | Only `exited` entries. `running`, `waiting`, `window-lost`, and `unknown` entries stay. | none |
| 3 | When the 7-day drop runs | `ccl list` and the TUI's first load drop each `exited` entry whose `updatedAt` is more than 7 days old. A refresh tick drops nothing. | none |
| 3 | The TUI key | `x` in the sessions pane removes the selected `exited` session after a second `x`, as `c` confirms a close. On any other status it shows a status line and removes nothing. | none |
| 3 | The registry call | Use `Registry.Remove(name)`. The `registry` component keeps ownership of the file. | none |
| 4 | Where the session files are read | The `registry` component reads `~/.claude/sessions/*.json`, beside its existing `waiting` reader. It decodes only `pid`, `sessionId`, `cwd`, and `status`, and skips a file whose `pid` is not alive. | none |
| 4 | How an external row shows | `ccl list` and the TUI show it with the label `external`, under the project whose folder equals its `cwd`. It reads `running` or `waiting`. `ccl list --json` adds `"external": true`. | none |
| 4 | What an external row allows | `enter` brings its window forward through the step 1 `Focus` call. The window comes from the tty of its `pid`. `c`, `x`, `r`, and `ccl close` refuse it with a status line. `ccl` never writes it to the registry. | none |
| 4 | A session folder below a project folder | Match only an exact folder. A `cwd` inside a project's subfolder does not count. | none |
| 5 | How the trust prompt is offered | On a terminal, `ccl project add` asks `Open Claude Code in {folder} to accept the trust prompt? [y/N]`. On yes, it opens a Terminal window that runs `claude` in the folder. The window is not a registry entry. | none |
| 5 | How the add finishes | It checks the trust flag every 2 seconds for up to 2 minutes, then adds the project. On timeout it fails as now and names the folder. | none |
| 5 | The TUI add prompt | On an untrusted folder, the status line offers to open Claude Code there on a second `enter`. It then waits as the CLI does, with a status line that says so. | none |
| 5 | `--json` or no terminal | Fail as now, with no question and no window | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | A test presses `enter` on a running session with a fake terminal. `Focus` receives the entry's window id, and nothing opens. | No noise | local |
| 1 | A test presses `enter` on an exited session. Nothing opens, nothing comes forward, and the status line names `r`. | No noise | local |
| 2 | A test moves a fake session from `running` to `waiting`. The fake backend receives one notification, and a second refresh sends none. | No noise | local |
| 2 | With the `notify` file set to `off`, the same move sends no notification | No noise | local |
| 3 | A test registry holds an exited entry 8 days old, an exited entry 1 day old, and a running entry. After `ccl list`, the last two remain. After `ccl list --prune`, only the running entry remains. | No noise | local |
| 4 | A test folder holds a live session file in a project folder, one in another folder, and one whose id the registry holds. Only the first shows as `external`. | No noise | local |
| 5 | With a fake terminal and a fake state file that turns trusted after the window opens, the add succeeds. With one that never turns trusted, the add fails and names the folder. | No noise | local |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |
| 2 | no | The step changes code. |
| 3 | no | The step changes code. |
| 4 | no | The step changes code. |
| 5 | no | The step changes code. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000108-enter-brings-a-live-session-forward | Enter brings a live session forward | 0000103 | minor | 0.29.0 | merged | ccl | |
| 2 | 0000109-waiting-sessions-stand-out | Waiting sessions stand out | 0000104 | minor | 0.30.0 | merged | ccl | |
| 3 | 0000110-clear-exited-sessions | Clear exited sessions | 0000105 | minor | 0.31.0 | merged | ccl | |
| 4 | 0000111-show-sessions-ccl-did-not-open | Show sessions ccl did not open | 0000106 | minor | 0.32.0 | merged | ccl | 1 |
| 5 | 0000112-project-add-offers-the-trust-prompt | Project add offers the trust prompt | 0000107 | patch | 0.32.1 | merged | ccl | |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 1 | #82 | tag v0.29.0 | 0.29.0 | 2026-12-09T04:12:22Z |
| 2 | #83 | tag v0.30.0 | 0.30.0 | 2026-12-09T04:43:15Z |
| 3 | #84 | tag v0.31.0 | 0.31.0 | 2026-12-09T05:05:41Z |
| 4 | #85 | tag v0.32.0 | 0.32.0 | 2026-12-09T05:25:36Z |
| 5 | #86 | tag v0.32.1 | 0.32.1 | 2026-12-09T05:42:54Z |
