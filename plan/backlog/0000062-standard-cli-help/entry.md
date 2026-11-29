---
title: "Backlog Entry: 0000062 - Standard help for every ccl command"
summary: "Add --help, -h, and ccl help {command} to every command, and state each command's side effects, so ccl project add opening a window is no surprise."
status: "open"
priority: "medium"
theme: "cli"
---
# Backlog Entry: 0000062 - Standard help for every ccl command

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-29

---

## Problem

`ccl project add {path}` checks trust, saves the project, and opens the first session in a new Terminal window. The contract at `src/projects/docs/interface-contract.md` says so. The `ccl --help` line for `project` doesn't mention the window. It reads "Add, list, remove, or set up a project: a local folder that Claude Code trusts" (`src/cli/project.go:35`). On 2026-11-29 the window surprised a reader of that help text.

No `ccl` command accepts a help flag:

- `ccl project --help` fails with `unknown project command "--help"`.
- `ccl open --help`, `ccl resume --help`, and `ccl close --help` fail with `unknown flag "--help"`.
- `ccl motion --help` and `ccl tui --help` print a usage error.

## Suggested Action

The human asked for the help behaviour of other CLI tools, such as `git` and `gh`. The Command Line Interface Guidelines at clig.dev describe the same behaviour:

1. `ccl`, `ccl --help`, `ccl -h`, and `ccl help` print the command list to stdout and exit 0.
2. `ccl {command} --help`, `ccl {command} -h`, and `ccl help {command}` print that command's help and exit 0. Each page holds a usage line, a short description, each flag, and one or two examples.
3. A help flag anywhere in the arguments shows help and runs nothing. `ccl project add . --help` opens no window.
4. `ccl project` with no subcommand prints its help. `ccl project add --help` prints the help for `add`.
5. Each page states what the command changes. For `project add` and `open`, that is the new window. For `close`, `update`, `restart`, `snapshot`, and `uninstall`, it is the windows they close or change.
6. A usage error prints one short message and "Run 'ccl {command} --help'" to stderr, and exits 2.

Acceptance: a test runs `--help`, `-h`, and `help {command}` for every registered command. It checks exit 0 and that no command runs. A second test checks that the `project add` page names the new Terminal window. The change stays in the `cli` component, with no schema change. Suggested bump: minor.

## Why Deferred

The human asked to run it in the next initiative with the other backlog entries.
