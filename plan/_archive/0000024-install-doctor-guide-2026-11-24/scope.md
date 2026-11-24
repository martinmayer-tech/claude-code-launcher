---
title: "Scope - Install, doctor, and user guide"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.12.0"
---
# Scope - Install, doctor, and user guide

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Version:** 0.12.0

## In Scope

- `ccl install` and `ccl uninstall`, with `--json`.
- The binary at `~/.local/bin/ccl`, signed ad hoc or with `CCL_SIGN_ID`.
- The hub folder and the hub supervisor agent.
- The three Automation probes and the hidden `ccl probe terminal`.
- The doctor checks for Claude Code, auth, Remote Control, sleep, window restore, and the install.
- The three levels `ok`, `warn`, and `fail`, with a fix.
- `docs/user-guide.md`, the component docs, and the living docs.

## Out of Scope

- Homebrew packaging of `ccl`.
- A notarised build.
- Sleep management. The human's own `caffeinate` keeps the Mac awake.
- A change to the hub allowlist. It keeps `install` and `uninstall` denied.

## Deferred

- The result of the three probes on a real Mac. The human runs `ccl doctor` after delivery. It blocks nothing in this step.
- A documented command for Remote Control availability. The check reads `claude --help` until one exists.
