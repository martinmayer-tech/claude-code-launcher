---
title: "Initiative: 0000114 - ccl knows where work stands"
summary: "Shows each project's git branch and each session's wait time, reopens sessions after a restart, adds project groups, and makes the coverage gate refuse a terminal."
status: "delivered"
---
# Initiative: 0000114 - ccl knows where work stands

**Goal:** the human sees from the TUI which branch each project sits on and how long each session has waited. After a crash or reboot, one key reopens the sessions the restart ended. One command opens a usual set of projects.

**Branch:** initiative/0000114-ccl-knows-where-work-stands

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
| 2 | none | none | none |
| 3 | registry | An `endedAtRestart` boolean field on each entry in `sessions.json`. A missing field reads as false. `SchemaVersion` stays 1. | additive |
| 4 | projects | A `groups/` folder in the ccl settings folder, beside `projects/`. Each file `groups/{group}` holds one project name per line. | additive |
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
| 1-5 | The coverage gate waits on a terminal | Always pipe into `scripts/coverage-gate.sh`: `go tool cover -func=cover.out \| scripts/coverage-gate.sh`. Never call it with no pipe. | none |
| 1-5 | Merging the initiative branch conflicts only on stamp lines: `Last updated`, a manifest's `feature`, `version`, or `updatedAt` | Keep this step's `Last updated`, `feature`, and `updatedAt` lines. For a component `version`, apply this step's bump to the initiative branch side. Run `go test ./...`, commit the merge as `{feature id}: Merge the initiative branch`, and carry on with no stop. Any other conflicting line still stops. | none |
| 1-5 | Merging the initiative branch conflicts where both sides added docs content, such as rows, list items, or sentences | Keep both sides, earlier step first. Set a coverage figure to the value measured after the merge. If both steps added the same ADR or backlog id, give this step's file the next free id and fix every line that cites it. Run `go test ./...` and carry on with no stop. A conflict in Go code still stops. | none |
| 1-5 | A key the step adds | No step adds a key. Step 3 widens `R` only. If a step needs a new key, stop. | none |
| 1-5 | The TUI needs a process run, such as `git` | Add a method to the `Backend` interface. The `cli` backend runs the process, and the `tui` component runs none itself. | none |
| 1 | How the branch is read | The `cli` backend runs `git -C {path} status --porcelain=v2 --branch --untracked-files=no` with a 2-second timeout. It reads the branch from `# branch.head`, and any change line means dirty. A detached head shows the first 7 characters of `# branch.oid`. | none |
| 1 | Untracked files | They don't count as dirty. Skipping them keeps the call fast in large folders. | none |
| 1 | When the TUI reads git | Off the UI loop, in a command, at the first load and then every 10 seconds. A failure, a timeout, or a folder that is not a repository shows no branch. | none |
| 1 | How the row shows it | The branch follows the project name in a dim colour, with `*` after it when dirty. A long branch name shortens with `…` to fit the pane. | none |
| 1 | `ccl project list` | A `BRANCH` column after the name, with `*` when dirty and blank when none. `--json` adds `"branch"` and `"dirty"`. | none |
| 2 | Where the wait starts for a `ccl` session | The entry's `updatedAt`. Reconcile stamps it when the status changes to `waiting`. | none |
| 2 | Where the wait starts for an external session | The registry decodes `statusUpdatedAt` from `~/.claude/sessions/{pid}.json`, beside the four fields it reads now. It reads the value as Unix milliseconds. | none |
| 2 | How the wait shows | `waiting <1m`, then whole minutes `12m`, hours `3h`, and days `2d`, rounded down. The TUI row updates on each refresh tick. `ccl list` shows the same text in its status column. | none |
| 2 | `--json` | `ccl list --json` adds `"waitingSince"` as an RFC 3339 time on a waiting session only | none |
| 3 | How the registry finds the boot time | The registry runs `sysctl -n kern.boottime` behind an interface with a fake. A failure marks nothing. | none |
| 3 | Which sessions count as ended at the restart | Reconcile sets `endedAtRestart` when it moves an entry from `running`, `waiting`, or `window-lost` to `exited`, and the entry's old `updatedAt` is before the boot time. `ccl close` and `ccl list --prune` never set it. | none |
| 3 | How the TUI offers the reopen | At the first load, if any entry has the flag, the status line reads `{n} sessions ended at the last restart. Press R to reopen them.` | none |
| 3 | What `R` does | If a snapshot job waits, `R` restores it as now. Otherwise `R` reopens each flagged session through the existing resume path, with its session id, in the project whose folder equals its `repoPath`. | none |
| 3 | A flagged session that can't reopen | An entry with no session id or no matching project stays flagged. The status line names it, and the other sessions still reopen. | none |
| 3 | After a reopen | The old entry's flag clears once its resume succeeds, so a second `R` reopens nothing twice | none |
| 3 | `ccl restore` | With no snapshot job waiting, it reopens the flagged sessions and prints one line per session. With a job waiting, it behaves as now. | none |
| 3 | `ccl list` | A flagged entry reads `exited (restart)`. `--json` adds `"endedAtRestart": true`. | none |
| 4 | Where groups live | The `projects` component owns `groups/{group}`. A group name follows the project name rule. | none |
| 4 | The commands | `ccl group add {group} {project}...`, `ccl group list [--json]`, and `ccl group remove {group}`. Each has a help page. `add` refuses an existing group name and an unknown project, and names each one. | none |
| 4 | `ccl open --group {group}` | It opens one session in each project, in the saved order, with each project's Remote Control setting. If one open fails, the rest still open, each failure prints, and the command exits non-zero. `--name` with `--group` is a usage error. | none |
| 4 | Rename and remove | `ccl project rename` rewrites the name in every group. `ccl project remove` drops the name from every group. A group left empty stays, and `ccl group list` shows it with no projects. | none |
| 4 | The TUI | No TUI change in this step | none |
| 5 | How the script detects a terminal | `[ -t 0 ]`. If standard input is a terminal, it prints the full piped command as a usage line to standard error and exits 2. | none |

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
| 1 | A fake backend gives one project branch `main` and dirty, and another no branch. The first row shows `main *`, and the second row shows no branch. | No noise | local |
| 1 | The git parser reads a sample of `--porcelain=v2 --branch` output for a clean branch, a dirty branch, and a detached head | No noise | local |
| 2 | With a fixed clock, a session that turned `waiting` 12 minutes earlier reads `waiting 12m` in the TUI row and in `ccl list` | No noise | local |
| 2 | An external session file with `statusUpdatedAt` 3 hours before the test clock reads `waiting 3h` | No noise | local |
| 3 | A fake boot time sits between two sessions' `updatedAt`. After both windows close, only the older session has `endedAtRestart`. | No noise | local |
| 3 | With no snapshot job, `R` calls resume once for each flagged session, and a second `R` calls none | No noise | local |
| 4 | A test saves a group of two projects and runs `ccl open --group`. The fake terminal opens one window in each folder, in order. | No noise | local |
| 4 | After `ccl project rename a b`, the group lists `b`. After `ccl project remove b`, the group lists neither. | No noise | local |
| 5 | With standard input on a terminal, `scripts/coverage-gate.sh` prints the usage line and exits 2 within a second. A piped call still passes. | No noise | local |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |
| 2 | no | The step changes code. |
| 3 | no | The step changes code. |
| 4 | no | The step changes code. |
| 5 | no | The step changes a script and its test. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000119-project-rows-show-the-git-branch | Project rows show the git branch | 0000115 | minor | 0.33.0 | merged | ccl | |
| 2 | 0000120-waiting-sessions-show-how-long | Waiting sessions show how long | 0000116 | minor | 0.34.0 | merged | ccl | |
| 3 | 0000121-reopen-sessions-after-a-restart | Reopen sessions after a restart | 0000117 | minor | 0.36.0 | merged | ccl | |
| 4 | 0000122-project-groups | Project groups | 0000118 | minor | 0.35.0 | merged | groups | |
| 5 | 0000123-coverage-gate-refuses-a-terminal | Coverage gate refuses a terminal | 0000113 | patch | 0.32.2 | merged | tools | |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 5 | #90 | tag v0.32.2 | 0.32.2 | 2026-12-10T13:10:37Z |
| 1 | #92 | tag v0.33.0 | 0.33.0 | 2026-12-10T13:34:59Z |
| 2 | #95 | tag v0.34.0 | 0.34.0 | 2026-12-10T14:18:01Z |
| 4 | #91 | tag v0.35.0 | 0.35.0 | 2026-12-10T22:34:49Z |
| 3 | #96 | tag v0.36.0 | 0.36.0 | 2026-12-13T13:05:43Z |
