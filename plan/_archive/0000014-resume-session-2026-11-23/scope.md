---
title: "Scope - Resume a past session"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.4.0"
---
# Scope - Resume a past session

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Version:** 0.4.0

## In Scope

- The `resume` component in `src/resume/`, with its manifest and docs.
- The transcript reader, the session list, and the resume logic.
- The `ccl resume` command file in `src/cli/`, and the `cli` docs that name it.
- The open-session check, the `--settings` fallback, and the 10 second failure rule.

## Out of Scope

- Repo aliases and roots. Step 4 adds the catalogue, and `{repo}` is a folder path until then.
- `ccl open`, `ccl list`, and `ccl close`. Steps 5 and 6 add them.
- Any change to a transcript file.

## Deferred

- A real `claude --resume` run needs a claude.ai login and an Automation grant. The human records its result. Nothing in the build waits on it.
- Alias resolution of `{repo}` waits for step 4. One function in the command file changes.
