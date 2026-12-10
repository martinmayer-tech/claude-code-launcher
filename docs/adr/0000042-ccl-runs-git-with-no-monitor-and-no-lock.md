---
title: "ADR 0000042: ccl runs git with no monitor and no lock"
summary: "ccl reads each project branch with git status, with the file system monitor off and no optional lock."
status: "accepted"
component: "cli"
version: "0.1.0"
---
# ADR-0000042 - ccl runs git with no monitor and no lock

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000119-project-rows-show-the-git-branch
**Component:** cli
**Date:** 2026-12-10

## Context

The TUI reads the git state of every project every 10 seconds. `git status` can run the command in the `core.fsmonitor` setting of a repository. It can also take the index lock to refresh the index.

## Decision

`ccl` runs `git --no-optional-locks -c core.fsmonitor=false -C {path} status`. It removes `GIT_DIR`, `GIT_WORK_TREE`, and `GIT_INDEX_FILE` from the environment.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Plain `git status` | Shorter | Runs a monitor command and takes a lock on each poll | A poll must not disturb the repository |
| Read `.git/HEAD` | No process | Gives no dirty state | The feature needs the dirty mark |

## Affected Components

| Component | Impact |
|-----------|--------|
| cli | Runs the process |
| tui | Draws the result |

## Consequences

**Positive:**
- A poll never blocks the human's own `git` commit with a lock.

**Negative:**
- A large repository with a monitor reads slower in `ccl`.

**Risks:**
- A filter setting of a repository can still run during `git status`.

## Related ADRs

- None

## Supersedes

- None

## Superseded By

- None
