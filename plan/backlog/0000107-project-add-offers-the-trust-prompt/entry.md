---
title: "Backlog Entry: 0000107 - Project add offers the trust prompt"
summary: "ccl project add fails on a folder that Claude Code does not trust yet, and leaves the human to find the fix."
status: "open"
priority: "low"
theme: "projects"
---
# Backlog Entry: 0000107 - Project add offers the trust prompt

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-09

---

## Problem

`projects.CheckTrusted` passes only when `~/.claude.json` holds `hasTrustDialogAccepted: true` for the folder (`src/projects/trust.go`). On 2026-12-07, `ccl project add` failed for `~/d/ravintio/north-star` with `ErrNotTrusted`. The human had to open Claude Code in the folder, accept the prompt, and run the add again.

## Suggested Action

- When Claude Code does not trust the folder yet, `ccl project add` on a terminal asks whether to open Claude Code there. On yes, it opens a Terminal window that runs `claude` in the folder.
- It then waits up to 2 minutes for the trust flag, and adds the project once the flag reads true.
- The TUI add prompt does the same after a second `enter`. Its status line shows that it waits for trust.
- `ccl` never writes `~/.claude.json`. The window is not a registry entry.
- With `--json`, or with no terminal, the command fails as it does now.

The check: with a fake terminal and a fake state file that turns trusted after the window opens, the add succeeds. With a state file that never turns trusted, the add fails after the wait and names the folder.

## Why Deferred

Filed at the human's request for initiative 0000102.
