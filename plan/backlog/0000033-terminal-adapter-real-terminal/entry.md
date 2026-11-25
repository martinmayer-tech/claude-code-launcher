---
title: "Backlog Entry: 0000033 - Terminal adapter fails on real Terminal"
summary: "The AppleScript adapter writes the word tab as its separator and lists windows too slowly, so open, list, and doctor fail on a real Mac."
status: "open"
priority: "high"
theme: "terminal"
---
# Backlog Entry: 0000033 - Terminal adapter fails on real Terminal

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-25

---

## Problem

`ccl install` on the MacBook reported three `FAIL` lines from its Terminal probes.

- `automation-terminal-window` failed with `open: unexpected osascript output "999tab/dev/ttys001\n"`.
- `automation-hub-bash` and `automation-launchd` failed with `list.applescript: terminal call timed out`.

The agent found two causes in `src/terminal/scripts/`.

- Inside a `tell application "Terminal"` block, `tab` names Terminal's tab class, not the tab character. `open.applescript` and `list.applescript` both join fields with `tab`, so the output holds the word `tab`. The Go parser in `src/terminal/osascript.go` then rejects it. A one-line check shows it: `tell application "Terminal" to return "a" & tab & "b"` returns `atabb`.
- `list.applescript` reads each window's properties one at a time. With 9 windows open it took 29 seconds. The adapter allows 15 seconds for each call.

Two more faults showed up in the same run.

- After the failed parse, `ccl` deleted the probe's launcher script before Terminal ran it. The probe window then showed `zsh: no such file or directory` for the launcher path.
- Every `FAIL` line gave the fix `Open Terminal once by hand, then run ccl doctor again`. That fix doesn't match a parse error or a timeout.

CI missed both causes. CI runs the fake adapter, which writes a real tab character. The real-Terminal contract suite runs only with `CCL_E2E=1`, and no step ran it.

## Suggested Action

- Join fields with `character id 9`, or set a separator outside the `tell` block, in every script under `src/terminal/scripts/`.
- Read window ids, ttys, and custom titles in bulk in `list.applescript`, so the call stays under the timeout with many windows open.
- Keep the launcher script until Terminal has started it, or until the window is gone.
- Make each `doctor` fix name the failure it follows: a parse error, a timeout, or a denied Automation grant.
- Add `/ccl` to `.gitignore`, because the user guide builds the binary in the repo root.
- Add a unit test that feeds the parser the word `tab` and checks the error. Run the `CCL_E2E=1` suite against real Terminal.

## Observable condition

On the MacBook with 9 or more Terminal windows open, `ccl doctor` reports `ok` for `automation-terminal-window`. The `CCL_E2E=1` terminal contract suite passes against real Terminal.

## Why Deferred

Found at the first real install after initiative 0000001 delivered. Initiative 0000031 picks it up as step 1.
