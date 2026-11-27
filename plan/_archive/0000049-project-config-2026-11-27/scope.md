---
title: "Scope - Project config and ccl project commands"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Project config and ccl project commands

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Version:** 0.13.0

## In Scope

- `ccl project add {path} [--name {name}]`, `ccl project list`, and `ccl project remove {name}`.
- The trust check against the folder's own entry in `~/.claude.json`, failing closed.
- The `projects` component, which owns `~/Library/Application Support/ccl/projects/{name}/` and its `path` file.
- The first session after an add, through the `sessions` component.
- The definition of a `ccl` project in the docs and the help text.

## Out of Scope

- The Remote Control setting (step 2 of initiative 0000041).
- Removal of `repos.json` and the root search (step 3).
- A TUI (step 4).
- Any write to `~/.claude.json`.

## Deferred

Nothing deferred.
