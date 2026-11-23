---
title: "Scope - Repo catalogue"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.2.0"
---
# Scope - Repo catalogue

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000008-repo-catalogue
**Version:** 0.2.0

## In Scope

- The `repos` component with its manifest, data contract, and docs.
- Roots from `CCL_ROOTS`, then the roots in `~/.ccl/repos.json`, then the default `~/d`.
- Aliases in the config file, each a name that points at one absolute path.
- A scan of the first level of each root for folders that hold `.git`.
- Resolution by exact name, then by unique prefix. An ambiguous or unknown name fails.
- The name rule `^[A-Za-z0-9._-]+$`.
- `ccl repos [--json] [name]`.

## Out of Scope

- A command that edits the config file.
- A scan below the first level of a root.
- Opening a session. Step 5 calls `repos.Resolve`.

## Deferred

Nothing deferred.
