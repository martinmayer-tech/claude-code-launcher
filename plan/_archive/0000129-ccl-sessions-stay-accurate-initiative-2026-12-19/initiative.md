---
title: "Initiative: 0000129 - ccl sessions stay accurate"
summary: "Fixes every open ccl backlog entry, so session rows, restart marks, and close actions match what runs."
status: "delivered"
---
# Initiative: 0000129 - ccl sessions stay accurate

**Goal:** each live Claude session shows as one row, even after a resume inside Claude Code. Restart marks survive a failed first check, and `ccl close` never closes an unrelated window. Wide project names fit their row, and an inherited CI failure shows before step 1 starts.

**Branch:** initiative/0000129-ccl-sessions-stay-accurate

**Status:** delivered

**Position:** 6

**Speed:** standard

**Step CI fixes:** stop

**Concurrency:** 3

## Chart outcomes

The human approved the chart on 2026-12-15 with each default below.

1. **Entry 0000128 lives in the pack.** Step 5 ships a ccl-owned fix with the same outcome. A scheduled CI run of `govulncheck` on `main` shows an advisory before any initiative starts. The pack change goes to `~/d/ravintio/zero` as its own entry.
2. **Entry 0000124 may need no code.** Step 4 checks in P0 whether a wide name can reach the row. If none can, the step closes the entry with that evidence and ships no code.
3. **Entry 0000125 has two parts.** Step 1 takes both. Part 1 hides a session file whose pid runs on a ccl row's tty. Part 2 lets the ccl row follow the new session id.
4. **Clarity check.** Each entry states a problem and a fix. The `## Criteria` table gives each one an observable condition.
5. **Guard check.** No entry widens a guard. Step 5 adds a CI workflow file, which no hook guards.
6. **Retrospectives.** The 0000114 retrospective filed zero entries 0000908 to 0000912. They belong to the pack, not to this initiative. The CI wait row in `## Decisions` covers the gap inside the steps.
7. **Migrations.** Resume detection found no pending migration.

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails.
- A step meets a fork that no `## Decisions` row covers.
- A step needs a destructive data change. Hard Limit 4 allows no pre-approval.

## Schema changes

**Unpredicted additive changes:** stop

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | registry | none. A row may take a new value in its existing `sessionId` field. | none |
| 2 | registry | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1-5 | none | none | none |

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
| 1-5 | Waiting for CI on the step PR | Before each wait, read `gh pr view --json mergeable`. If it reads `CONFLICTING`, merge the initiative branch first under the two merge rows above. Limit each wait to 15 minutes. If no run starts in that time, check `mergeable` again before you stop. | none |
| 1-5 | A key the step adds | No step adds a key. If a step needs a new key, stop. | none |
| 1 | How a session file maps to a ccl row | Match by process. A session file whose pid runs on the tty of a ccl row belongs to that row. The external list never shows it. | none |
| 1 | The row's session id after a resume inside Claude Code | The row takes the session id from the matched session file. Status, waiting time, `R`, and `ccl resume` then use the current conversation. | none |
| 2 | How the restart mark survives a failed first check | A change to `unknown` keeps the old `updatedAt`. A later change to `exited` then sets `endedAtRestart` when that time is before the boot. | none |
| 3 | How `ccl close` finds the window of an exited row | For a row that reads `exited`, skip the window lookup by tty. Use the window id, then the title, as now. | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1-5 | none | none | none |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | After a resume inside a ccl window, `ccl list` shows one row for the process, with the new session id | none | local |
| 2 | A test where the first reconcile after a boot fails ends with `endedAtRestart` set on the exited row | none | CI |
| 3 | A test where a shell window reuses an exited row's tty leaves that window open after `ccl close` | none | CI |
| 4 | P0 shows whether a wide name can reach the row. If one can, a test with that name keeps the row at its width. | none | CI |
| 5 | A scheduled CI run of `govulncheck` on `main` exists and runs | none | CI |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | It changes how the registry matches processes, which needs requirements |
| 2 | no | It changes reconcile state rules |
| 3 | no | It changes which window close acts on |
| 4 | no | P0 must first decide whether any code ships |
| 5 | yes | A chore with one exact task: add a scheduled CI job |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000130-resumed-sessions-show-once | Resumed sessions show once | 0000125 | patch | 0.36.3 | merged | registry | |
| 2 | 0000131-restart-mark-survives-a-failed-check | Restart mark survives a failed check | 0000127 | patch | 0.36.4 | merged | registry | |
| 3 | 0000132-close-skips-a-reused-tty | Close skips a reused tty | 0000126 | patch | 0.36.2 | merged | sessions | |
| 4 | 0000133-wide-project-names-fit-the-row | Wide project names fit the row | 0000124 | patch | 0.36.1 | merged | tui | |
| 5 | 0000134-scheduled-vulnerability-check | Scheduled vulnerability check | 0000128 | patch | 0.36.5 | merged | tools | |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 4 | #102 | tag v0.36.1 | 0.36.1 | 2026-12-15T03:30:22Z |
| 3 | #103 | tag v0.36.2 | 0.36.2 | 2026-12-15T03:45:58Z |
| 1 | #104 | tag v0.36.3 | 0.36.3 | 2026-12-19T11:52:45Z |
| 2 | #106 | tag v0.36.4 | 0.36.4 | 2026-12-19T12:09:03Z |
| 5 | #105 | tag v0.36.5 | 0.36.5 | 2026-12-19T12:16:05Z |
