---
title: "Backlog Entry: 0000060 - A terminal query delays every ccl command"
summary: "Bubble Tea queries the terminal background when ccl starts, so a terminal that doesn't answer delays every command by up to 5 seconds."
status: "open"
priority: "medium"
theme: "tui"
---
# Backlog Entry: 0000060 - A terminal query delays every ccl command

**Source feature:** 0000052-session-tui

**Source phase:** P3

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-28

---

## Problem

`bubbletea` v1.3.10 calls `lipgloss.HasDarkBackground()` in its package `init` (`tea_init.go`). The call runs in every `ccl` command that writes to a terminal, not only in the TUI. A terminal that doesn't answer the OSC 11 query delays the command by up to 5 seconds. Terminal.app answers at once. A pseudo terminal in a test run does not answer, and the first frame took about 5 seconds.

## Suggested Action

Keep the TUI import out of the main `ccl` start-up path. One way is a second binary that `ccl tui` starts. Another way is to wait for Bubble Tea v2, which removes the workaround. Time `ccl --help` in a terminal that doesn't answer to verify the fix.

## Why Deferred

Step 4 of initiative 0000041 approved the three modules and the single binary. A second binary changes the install and the signing steps, so it needs its own design. Source: retrospective `plan/retrospectives/0000052-session-tui-2026-11-28.md`.
