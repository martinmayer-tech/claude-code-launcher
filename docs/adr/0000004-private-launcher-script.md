---
title: "ADR 0000004: Run Claude Code through a private launcher script"
summary: "Terminal runs only a 0700 launcher script that ends in exec with every argument single-quoted."
status: "proposed"
component: "terminal"
version: "0.2.0"
---
# ADR-0000004 - Run Claude Code through a private launcher script

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Component:** terminal
**File:** `docs/adr/0000004-private-launcher-script.md`
**Date:** 2026-11-23

## Context

Terminal's `do script` runs a command string in a shell. A repo name with quotes, `$()`, or backticks in that string would run as shell code.

## Decision

`Open` writes a launcher script with mode `0700` into a launcher folder with mode `0700`. The script changes to the working folder and runs `exec` on the command. It wraps each value in single quotes and writes each inner single quote as `'\''`. Terminal receives only the launcher path. The script starts with `#!/bin/sh`.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Pass the full command to `do script` | No file | Quoting must work in both AppleScript and the shell | It doubles the injection surface. |
| Environment variables for each value | No quoting in the script | Terminal's `do script` cannot set them per window | It does not work without a wrapper script. |

## Affected Components

| Component | Impact |
|-----------|--------|
| terminal | Owns the launcher files. |

## Consequences

**Positive:**
- A value reaches `claude` as one argument, whatever characters it holds.
- A test can run the launcher with a stub command.

**Negative:**
- Each open leaves a file that the close step removes.

**Risks:**
- A caller that never closes a window leaves its launcher behind. The file holds no secret.

## Related ADRs

- ADR-0000003 - related-to

## Supersedes

- none

## Superseded By

- none
