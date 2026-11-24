---
title: "ADR 0000005: Run fixed AppleScript files and pass values through argv"
summary: "The terminal component embeds one AppleScript file per operation and passes every value through argv, so user text never enters script source."
status: "accepted"
component: "terminal"
version: "0.3.0"
---
# ADR-0000005 - Run fixed AppleScript files and pass values through argv

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Component:** terminal
**File:** `docs/adr/0000005-fixed-applescript-files-with-argv.md`
**Date:** 2026-11-23

## Context

`ccl` opens and closes Terminal windows. A repo name, a path, or a window title comes from the user. AppleScript built from that text allows injection.

## Decision

The `terminal` component embeds one `.applescript` file per operation. It runs each as `/usr/bin/osascript {file} {args...}` through `exec.Command`, with no shell. Every value reaches the script through `on run argv`. No script holds a value from the caller. The adapter writes the files into the private launcher folder and compares them to the embedded source before it runs them.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| `osascript -e` with a built string | One call, no files | Every value needs escaping, and one miss allows injection | It puts user text in source. |
| JavaScript for Automation | Typed arguments | A second language and a different error format | It adds a new surface for no gain. |
| Scripting Bridge from Go | No `osascript` process | Needs cgo and a third-party bridge | It breaks the standard-library rule. |

## Affected Components

| Component | Impact |
|-----------|--------|
| terminal | Sets how every window operation runs. |

## Consequences

**Positive:**
- A hostile name cannot change what AppleScript runs.
- `osacompile` checks each script in CI.

**Negative:**
- Each operation needs its own file and a small parser for its output.

**Risks:**
- A later step may add a script that builds source from text. Review checks each new `.applescript` file for `argv` use.

## Related ADRs

- ADR-0000001 - related-to

## Supersedes

- none

## Superseded By

- none
