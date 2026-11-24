---
title: "Scope - Hub session"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.6.0"
---
# Scope - Hub session

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000020-hub-session
**Version:** 0.6.0

## In Scope

- The `hub` component with its manifest and docs.
- The hub folder files: `CLAUDE.md`, the `ccl` skill, and `.claude/settings.json`.
- The allowlist, the ask list, and the deny list.
- `ccl hub start` with `--json`.
- The registry entry named `hub` with the hub flag.
- The single-hub check and the resume of the hub session.
- A read of the update status file at start.

## Out of Scope

- Restart of a failed hub. Step 11 owns the supervisor.
- Writing the update status file. Step 9 owns it.
- The `list` and `close` commands. Step 6 owns them.
- Writing the hub folder at install time. Step 12 owns install.
- A watch of the window after it opens.

## Deferred

- The real-window run needs a claude.ai login and an Automation grant. The human runs it and records the result.
- The deny, ask, and allow order needs a check in a real hub session. The human verifies that `close --all` prompts.
