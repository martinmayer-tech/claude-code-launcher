---
title: "Requirement: REQ-001 - Help pages and flags"
summary: "Every registered command answers -h, --help, and help {command} with a page and exit 0."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Help pages and flags

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I run `ccl {command} --help` or `ccl help {command}`, so that I read how the command works before it runs.

## Functional Requirements
- Every registered command, hidden ones included, has a help page: a usage line, a description, each flag, and one or two examples.
- `ccl`, `ccl --help`, `ccl -h`, and `ccl help` print the command list. Help goes to stdout and exits 0.
- `ccl {command} --help`, `ccl {command} -h`, and `ccl help {command}` print the page of the command.
- The `project` command has a page for `add`, `list`, `remove`, and `set`. `ccl project add --help` and `ccl help project add` print the page of `add`.
- `ccl project` with no subcommand prints the `project` page and exits 0.
- With `--json`, a page prints as one JSON object.

## Acceptance Criteria
- [ ] AC-1: Every command answers the three forms
  - Given the registry of commands
  - When a test runs `{command} --help`, `{command} -h`, and `help {command}` for each command
  - Then each call exits 0 and prints a page with a usage line and a description
- [ ] AC-2: Project subcommands and the bare call
  - Given the `project` command
  - When the human runs `ccl project add --help` and `ccl project`
  - Then the first prints the `add` page and the second prints the `project` page, both with exit 0
- [ ] AC-3: A missing page fails the build
  - Given a registered command
  - When its page lacks a usage line or a description
  - Then a test fails and names the command

## Dependencies
- none
