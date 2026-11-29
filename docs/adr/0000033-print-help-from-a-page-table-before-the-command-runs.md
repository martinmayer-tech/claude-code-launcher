---
title: "ADR 0000033: Print help from a page table before the command runs"
summary: "A table holds one help page for each command, and Run prints the page for a help flag before it calls the command."
status: "accepted"
component: "cli"
version: "0.1.0"
---
# ADR-0000033 - Print help from a page table before the command runs

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Component:** cli
**File:** `docs/adr/0000033-{slug}.md`
**Date:** 2026-11-29

## Context

No `ccl` command answers a help flag. Each command parses its own arguments, so a help flag reaches the parser and fails. A help flag next to other arguments, as in `ccl project add . --help`, must run nothing.

## Decision

A table in `help.go` holds one `Help` page for each command name. `Run` finds the command, scans the arguments after its name, and prints the page when one argument equals `-h` or `--help`. The command never runs. `ccl help {command}` prints the same page. A command with subcommands lists a page for each one. A usage error prints a pointer to the page of its command on stderr. A test fails for any registered command with no page.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Each command parses its own help flag | No central scan | Fourteen parsers drift apart, and a missed flag runs the command | The chart requires that help runs nothing. |
| A command-line library such as cobra | Standard help for free | A new module and a rewrite of every command | The step adds no module. |

## Affected Components

| Component | Impact |
|-----------|--------|
| cli | Adds the page type, the dispatch, and a page for each command. |

## Consequences

**Positive:**
- One place decides help, so no command can run on a help flag.
- A test over the registry catches a command with no page.

**Negative:**
- A value equal to `-h` or `--help` can't reach a command.

**Risks:**
- A page can drift from the flags of its command.

## Related ADRs

- ADR-0000027 - related-to

## Supersedes

- none

## Superseded By

- none
