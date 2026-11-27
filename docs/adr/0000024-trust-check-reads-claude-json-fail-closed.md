---
title: "ADR 0000024: The trust check reads claude.json and fails closed"
summary: "ccl project add passes only when the folder's own entry in ~/.claude.json has hasTrustDialogAccepted true."
status: "accepted"
component: "projects"
version: "0.1.0"
---
# ADR-0000024 - The trust check reads claude.json and fails closed

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Component:** projects
**File:** `docs/adr/0000024-trust-check-reads-claude-json-fail-closed.md`
**Date:** 2026-11-27

## Context

Claude Code records folder trust in `~/.claude.json` under `projects`. `ccl` must open only folders that the human trusts. The file belongs to Claude Code, and its layout can change.

## Decision

`projects.CheckTrusted` reads `~/.claude.json` and looks up the folder's own path under `projects`. It passes only when that entry has `hasTrustDialogAccepted: true`. A trusted parent does not count. A missing file, a missing `projects` key, or a missing flag fails, and the error names the file and the key. The check tries the given path and the symlink-resolved path. It never writes the file and copies no other value out of it.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Accept a trusted parent | Fewer refusals | Opens a folder that the human never trusted | The human set the rule on 2026-11-27 |
| Pass when the file is missing | Works on a fresh install | Opens untrusted folders | Fails open |
| Ask Claude Code through its CLI | No file parse | No command reports trust | No such interface exists |

## Affected Components

| Component | Impact |
|-----------|--------|
| projects | Adds the check. |
| cli | Reports the failure. |

## Consequences

**Positive:**
- An untrusted folder never becomes a project.
- Each failure names the file and key, so the human can fix it.

**Negative:**
- A change to the `~/.claude.json` layout refuses every folder until `ccl` updates.

**Risks:**
- A symbolic link can hide a trusted folder. The two-path lookup covers it.

## Related ADRs

- ADR-0000023 - related-to

## Supersedes

- none

## Superseded By

- none
