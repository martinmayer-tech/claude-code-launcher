---
title: "Scope - Terminal adapter"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.2.0"
---
# Scope - Terminal adapter

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Version:** 0.2.0

## In Scope

- The `terminal` component in `src/terminal/`, with its manifest and docs.
- The `Terminal` interface, the AppleScript adapter, and the fake.
- Two fixed AppleScript files, one to open a window and one to close it.
- A `0700` launcher script that runs `exec` with each argument quoted.
- The window title `ccl:{name}:{uuid}`, and a result with the window id and the tab tty.
- A timeout on every call, and a permission error for error -1743.
- One contract suite that runs against the fake always and against real Terminal when `CCL_E2E=1`.

## Out of Scope

- Any `ccl` command. Step 5 adds `ccl open`.
- Session state. Step 3 adds the registry.
- Terminal emulators other than Terminal.app.

## Deferred

- The real-window contract run needs an Automation grant. The human records its result. Nothing in the build waits on it.
