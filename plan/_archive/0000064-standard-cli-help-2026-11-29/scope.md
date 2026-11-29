---
title: "Scope - Standard help for every ccl command"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Standard help for every ccl command

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Version:** 0.19.0

## In Scope

- A help page for every registered command, hidden commands included.
- The `-h`, `--help`, and `help {command}` forms, and pages for the `project` subcommands.
- A `Changes` text on each page that states the effect of the command.
- The usage error pointer on stderr.
- The interface contract, the component manifest, and the user guide.

## Out of Scope

- A new Go module.
- Shell completion and man pages.
- Colour in help output.
- Help for the TUI keys.

## Deferred

- Help for the TUI keys waits for a request. The TUI footer lists the keys until then.
