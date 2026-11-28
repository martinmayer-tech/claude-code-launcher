---
title: "Scope - Remove the hub"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Remove the hub

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Version:** 0.17.0

## In Scope

- Delete `src/hub/` and `src/cli/hub.go` with their tests and docs.
- The legacy cleanup in `ccl install` and `ccl uninstall`.
- Remove the `hub` field from `sessions.json` entries and `job.json` sessions, and `IncludeHub` from the job.
- Remove the hub exclusion from `close --all` and `snapshot`, the hub step from `update`, and the HUB column from `ccl list`.
- Remove the hub checks and the hub Bash probe.
- Correct `src/resume/docs/scope.md`, which still names the repo catalogue.
- Update the docs, the ADR statuses, and `product.yml`.

## Out of Scope

- Animated characters (step 7 of initiative 0000041).
- A replacement for phone control.
- Closing an open hub window.

## Deferred

- None.
