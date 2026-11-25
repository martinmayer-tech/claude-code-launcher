---
title: "Scope - Terminal adapter works on real Terminal"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Terminal adapter works on real Terminal

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Version:** 0.12.1

## In Scope

- Join fields with `character id 9` in `open.applescript` and `list.applescript`.
- Read ids and ttys in bulk, then titles in one more call, in `list.applescript`.
- Keep the launcher after a parse failure or a timeout in `Open`.
- Name the failure in each doctor fix: parse error, timeout, or denied grant.
- Add `/ccl` to `.gitignore`.
- Hang up the programs on a window's tty before `close.applescript` closes it, and map error -1719 to `ErrWindowNotFound`. The real-Terminal run found this fault in P2.
- Add a unit test that feeds the parser the word `tab`.

## Out of Scope

- Any change to the `Terminal`, `Lister`, or `Sender` Go interfaces.
- Other terminal emulators.
- Resume by repo name (backlog 0000027) and the hub status file (backlog 0000030).

## Deferred

- The `CCL_E2E=1` run on real Terminal. It needs the Automation grant. If the step session lacks it, the human runs it after the step. It blocks nothing in CI.
