---
title: "Scope - Hub supervisor"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.11.0"
---
# Scope - Hub supervisor

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000022-hub-supervisor
**Version:** 0.11.0

## In Scope

- `ccl hub ensure` with `--json`.
- The check of the registry entry, the tty, and the process.
- The backoff of three starts in ten minutes, and `hub-health.json`.
- The lifecycle lock and the skip while a job is open.
- `ccl hub agent install` and `ccl hub agent remove`, and the launch agent plist.
- Component docs, the data contract for `hub-health.json`, and the living docs.

## Out of Scope

- Sleep management. The human's own `caffeinate` keeps the Mac awake.
- A call to `Agent.Install` from `ccl install`. Step 12 owns install.
- A change to the hub folder, the allowlist, or the update status files.
- A watch of the window between timer runs.

## Deferred

- The real-window run of the agent needs a claude.ai login and an Automation grant. The human runs it and records the result.
- The check that launchd opens a Terminal window from a user agent needs the real Mac. The human verifies it.
