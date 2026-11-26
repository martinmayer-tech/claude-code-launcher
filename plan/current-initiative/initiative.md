---
title: "Initiative: 0000031 - Terminal fixes"
summary: "Makes ccl work against real Terminal, then fixes resume by repo name and the hub's update status file."
status: "active"
---
# Initiative: 0000031 - Terminal fixes

**Goal:** Make `ccl` open, list, and close real Terminal windows, and make `ccl doctor` pass on the MacBook. After the human tests that fix, add the open product backlog: resume by short repo name (0000027) and the hub's update status file name (0000030).

**Branch:** initiative/0000031-terminal-fixes

**Status:** active

**Position:** 2

**Speed:** standard

**Step CI fixes:** allowed

**Concurrency:** 3

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails twice after its own fix attempt.
- A step meets a fork that no `## Decisions` row covers.
- Step 1 merges. The chart holds step 1 only, so the driver ends there. The human runs `ccl install` and `ccl doctor` at the MacBook. The coordinator then adds steps for 0000027 and 0000030 in one coordinator PR.

## Schema changes

**Unpredicted additive changes:** stop

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | none | none | none |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | none | none | none |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1 | The real-Terminal suite needs `CCL_E2E=1` and opens real windows | Run it in P3 on this Mac. Close every window the suite opens. Record the result in the acceptance evidence. | none |
| 1 | The step session lacks the Terminal Automation grant, and `osascript` returns error -1743 | Record the real-Terminal suite as human-verified, and carry on. The human test after step 1 covers it. | none |
| 1 | A window closes while `list.applescript` reads it | Skip that window and keep the rest | none |
| 1 | A bulk read can't return the custom title of every window | Read ids and ttys in bulk, then read titles in one more call. Keep each call under the timeout. | none |
| 1 | The fix changes the terminal contract that `sessions`, `resume`, `lifecycle`, or `install` call | Keep the Go interface unchanged. Change only the scripts, the parser, and the probe cleanup. | none |
| 1 | `doctor` can't tell a denied grant from a timeout | Report the raw failure and name both causes in the fix text | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | `list.applescript` ends within 5 seconds with 9 windows open | 29 seconds with 9 windows open. The script reads each window's properties in its own Apple event. | `time osascript src/terminal/scripts/list.applescript` on the MacBook, 2026-11-25 |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | The parser rejects output that holds the word `tab` in place of a tab character | Deterministic | CI |
| 1 | `open.applescript` and `list.applescript` return tab-separated fields from real Terminal | Needs the Automation grant | local |
| 1 | `list.applescript` ends within 5 seconds with 9 windows open | Apple event times vary by a few seconds. The 5-second target sits 10 seconds under the call timeout. | local |
| 1 | A failed probe never deletes a launcher script that Terminal hasn't started | Deterministic with the fake adapter | CI |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000032-terminal-adapter-real-terminal | Terminal adapter works on real Terminal | 0000033 | patch | 0.12.1 | merged | terminal | |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 1 | #20 | tag v0.12.1 | 0.12.1 | 2026-11-25T07:47:46Z |
