---
title: "Requirement: REQ-001 - Repo roots"
summary: "The roots come from CCL_ROOTS, then the config file, then the default ~/d."
status: "active"
version: "0.2.0"
---
# Requirement: REQ-001 - Repo roots

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000008-repo-catalogue
**Source:** US-001
**Priority:** must-have

## User Story

As an operator, I set repo roots with `CCL_ROOTS` or a config file, so that `ccl` scans the folders that hold my repos.

## Functional Requirements
- `repos.Load(path)` reads the config file at `path`. A missing file gives an empty config and no error.
- The config holds `schemaVersion`, `roots`, and `aliases`. A bad JSON file, an unknown `schemaVersion`, or an alias name outside the name rule returns an error that names the file.
- `repos.Roots(cfg, env, home)` returns the roots in this order of precedence: `CCL_ROOTS`, then `cfg.Roots`, then `~/d`.
- `CCL_ROOTS` holds paths separated by `:`. `Roots` drops an empty entry.
- A root that starts with `~/` or equals `~` expands to the home folder.
- `repos.ConfigPath(home)` returns `{home}/.ccl/repos.json`.

## Acceptance Criteria
- [ ] AC-1: Environment overrides config
  - Given `CCL_ROOTS` is `/a:/b` and the config lists `/c`
  - When `Roots` runs
  - Then it returns `/a` and `/b`
- [ ] AC-2: Config overrides the default
  - Given `CCL_ROOTS` is empty and the config lists `/c`
  - When `Roots` runs
  - Then it returns `/c`
- [ ] AC-3: The default applies
  - Given `CCL_ROOTS` is empty and the config has no roots
  - When `Roots` runs with home `/h`
  - Then it returns `/h/d`

## Dependencies
- None.
