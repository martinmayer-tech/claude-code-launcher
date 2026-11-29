---
title: "ADR 0000026: The project list is the only source of folders"
summary: "ccl opens a folder only when a project of that name exists, and the repos component goes."
status: "accepted"
component: "cli"
version: "0.1.0"
---
# ADR-0000026 - The project list is the only source of folders

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Component:** cli
**File:** `docs/adr/0000026-project-list-is-the-only-source-of-folders.md`
**Date:** 2026-11-27

## Context

The `repos` component scans roots from `~/.ccl/repos.json`, or `~/d` by default, and resolves a short name through its aliases. Since step 1, a project is a folder that the human added and that Claude Code trusts. The scan lets `ccl` open folders that nobody added. It also keeps the config for many folders in one file, which the human rejected.

## Decision

`ccl open` and `ccl resume` accept a project name and nothing else. They look the name up with `projects.Store.Get`. A name with no project fails and names `ccl project add`. The `repos` component, `ccl repos`, and `~/.ccl/repos.json` go. `ccl project list` replaces `ccl repos`. Nothing reads, reports, or deletes an old `~/.ccl/repos.json`. The human dropped the doctor warning on 2026-11-28. This supersedes ADR-0000009 and ADR-0000010.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Keep the scan as a fallback | Old short names keep working | `ccl` opens folders that nobody added | The goal is trusted projects only |
| Keep a path argument | Opens a folder quickly | Skips the trust check that `ccl project add` runs | The chart asks for a name and nothing else |
| Delete the old file in `ccl doctor` | The file goes at once | A diagnostic command changes data | The chart says nothing deletes it |

## Affected Components

| Component | Impact |
|-----------|--------|
| repos | Removed with its data contract. |
| cli | Resolves a project name. Drops `ccl repos`. |
| projects | Unchanged. It owns the project list. |

## Consequences

**Positive:**
- One source of folders, and each folder passed the trust check.
- No config outside the `ccl` data folder.

**Negative:**
- A person must add each folder with `ccl project add` before `ccl open` works.
- A path argument no longer works.

**Risks:**
- A script that calls `ccl repos` breaks. The changelog carries a `Breaking:` line.

## Related ADRs

- ADR-0000023 - related-to

## Supersedes

- ADR-0000009
- ADR-0000010

## Superseded By

- none
