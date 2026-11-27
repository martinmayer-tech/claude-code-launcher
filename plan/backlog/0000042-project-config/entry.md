---
title: "Backlog Entry: 0000042 - Project config and ccl project commands"
summary: "Adds ccl project add, list, and remove, with one config folder for each trusted project."
status: "open"
priority: "high"
theme: "projects"
---
# Backlog Entry: 0000042 - Project config and ccl project commands

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-27

---

## Problem

`ccl` finds repos by searching the roots in `~/.ccl/repos.json`, or `~/d` when that file is missing. Any folder under a root can open, whether or not Claude Code trusts it. The human wants `ccl` to open only folders that the human added on purpose.

## Suggested Action

Add `ccl project add {path}`, `ccl project list`, and `ccl project remove {name}`.

`ccl project add {path}` works in this order:

1. Read `~/.claude.json` and find the `projects` entry for the folder's absolute path.
2. If that entry's `hasTrustDialogAccepted` isn't `true`, fail and name the folder. A trusted parent folder doesn't count.
3. If `~/.claude.json` is missing, or the `projects` key or the flag is missing, fail closed. Name the file and the key the check looked for.
4. Name the project after the folder's base name. A `--name` flag sets another name. If a project of that name exists, fail.
5. Create `~/Library/Application Support/ccl/projects/{name}/` and write the folder path to a `path` file there.
6. Open the first session in the folder.

At each launch, `ccl` reads `projects/` to build its project list. Each later setting gets its own file in the project's folder, and no file holds config for more than one project.

The docs and help text define a `ccl` project as a local folder that Claude Code trusts. This keeps it apart from Projects in the Claude apps.

Observable conditions:

- With a fake `~/.claude.json`, `ccl project add` fails for a folder whose own entry isn't trusted, even when Claude Code trusts its parent.
- `ccl project add` fails with the file and key named when `~/.claude.json` has no `projects` key.
- After `ccl project add`, `ccl project list` shows the project in a new process.

## Why Deferred

The human set the design on 2026-11-27, after initiative 0000031 shipped. It needs its own discovery run.
