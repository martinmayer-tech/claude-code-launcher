---
title: "Initiative: 0000031 - Terminal fixes"
summary: "Makes ccl work against real Terminal, then fixes resume by repo name and the hub's update status file."
status: "delivered"
---
# Initiative: 0000031 - Terminal fixes

**Goal:** Make `ccl` open, list, and close real Terminal windows, and make `ccl doctor` pass on the MacBook. After the human tests that fix, clear the open product backlog in entries 0000027, 0000030, and 0000040.

**Branch:** initiative/0000031-terminal-fixes

**Status:** delivered

**Position:** 5

**Speed:** standard

**Step CI fixes:** allowed

**Concurrency:** 3

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails twice after its own fix attempt.
- A step meets a fork that no `## Decisions` row covers.
- Step 1 merged before steps 2 to 4 joined the chart. The coordinator starts the driver for steps 2 to 4 after the human reports the result of `ccl install` and `ccl doctor` at the MacBook.

## Schema changes

**Unpredicted additive changes:** stop

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | hub | New `stopped` state value in `hub-health.json` | additive |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1 | The real-Terminal suite needs `CCL_E2E=1` and opens real windows | Run it in P3 on this Mac. Close every window the suite opens. Record the result in the acceptance evidence. | none |
| 1 | The step session lacks the Terminal Automation grant, and `osascript` returns error -1743 | Record the real-Terminal suite as human-verified, and carry on. The human test after step 1 covers it. | none |
| 1 | A window closes while `list.applescript` reads it | Skip that window and keep the rest | none |
| 1 | A bulk read can't return the custom title of every window | Read ids and ttys in bulk, then read titles in one more call. Keep each call under the timeout. | none |
| 1 | The fix changes the terminal contract that `sessions`, `resume`, `lifecycle`, or `install` call | Keep the Go interface unchanged. Change only the scripts, the parser, and the probe cleanup. | none |
| 1 | `doctor` can't tell a denied grant from a timeout | Report the raw failure and name both causes in the fix text | none |
| 2-4 | Two steps conflict on the same file | Keep both changes | none |
| 2 | The `ccl resume` argument holds a `/` | Treat it as a folder path, as today | none |
| 2 | The repo config has no roots | Fail with the error that `ccl repos` prints for an empty config | none |
| 2 | A name matches no repo and holds no `/` | Exit non-zero and say that no repo matches | none |
| 3 | The hub docs name `update-status.json` | Change them to the name that `lifecycle` writes | none |
| 3 | `hub` must import the file name from `lifecycle` | Allowed. `src/hub/supervisor.go` already imports `lifecycle`. | none |
| 4 | How the supervisor stops | After 3 starts inside the backoff window with no hub running, write a stopped state. Open nothing until `ccl hub start` clears it. | none |
| 4 | A start opens a window and then fails | Close that window through the terminal adapter, then return the error. Count it as a start. | none |
| 4 | No command reports hub health today | Print the stopped state from `ccl hub ensure` and in its log line. Add no new command. | none |
| 4 | The stopped state needs a new value in `hub-health.json` | Add the value. Keep the schema version, because old readers treat an unknown state as unhealthy. | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | `list.applescript` ends within 5 seconds with 9 windows open | 29 seconds with 9 windows open. The script reads each window's properties in its own Apple event. | `time osascript src/terminal/scripts/list.applescript` on the MacBook, 2026-11-25 |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | The parser rejects output that holds the word `tab` in place of a tab character | Deterministic | CI |
| 1 | `open.applescript` and `list.applescript` return tab-separated fields from real Terminal | Needs the Automation grant | local |
| 1 | `list.applescript` ends within 5 seconds with 9 windows open | Apple event times vary by a few seconds. The 5-second target sits 10 seconds under the call timeout. | local |
| 1 | A failed probe never deletes a launcher script that Terminal hasn't started | Deterministic with the fake adapter | CI |
| 2 | With a fake repo list, `ccl resume {short name}` lists the sessions of the matching repo | Deterministic with fakes | CI |
| 2 | An ambiguous name exits non-zero and names the candidates | Deterministic | CI |
| 3 | A status that `lifecycle` writes shows in `ccl hub start` with fakes | Deterministic with fakes | CI |
| 4 | With a fake hub that never starts, `ccl hub ensure` opens at most 3 windows over 2 hours | Deterministic with an injected clock | CI |
| 4 | A failed start closes the window it opened | Deterministic with the fake adapter | CI |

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
| 1 | 0000032-terminal-adapter-real-terminal | Terminal adapter works on real Terminal | 0000033 | patch | 0.12.1 | merged | terminal | |
| 2 | 0000035-resume-by-repo-name | Resume by short repo name | 0000027 | patch | 0.12.4 | merged | resume | |
| 3 | 0000037-hub-reads-update-status | Hub reads the update status file | 0000030 | patch | 0.12.2 | merged | hub | |
| 4 | 0000039-hub-supervisor-stops | Hub supervisor stops after failed starts | 0000040 | patch | 0.12.3 | merged | hub | |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 1 | #20 | tag v0.12.1 | 0.12.1 | 2026-11-25T07:47:46Z |
| 3 | #22 | tag v0.12.2 | 0.12.2 | 2026-11-26T07:07:58Z |
| 4 | #23 | tag v0.12.3 | 0.12.3 | 2026-11-26T07:17:14Z |
| 2 | #24 | tag v0.12.4 | 0.12.4 | 2026-11-26T08:19:36Z |
