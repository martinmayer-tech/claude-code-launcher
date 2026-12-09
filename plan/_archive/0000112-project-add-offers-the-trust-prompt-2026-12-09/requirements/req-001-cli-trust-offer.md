---
title: "Requirement: REQ-001 - cli trust offer"
summary: "ccl project add offers to open Claude Code in an untrusted folder, waits for the trust flag, and then adds the project."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - cli trust offer

**Feature:** 0000112-project-add-offers-the-trust-prompt
**Source:** US-001, US-003
**Priority:** must-have

## User Story

As a `ccl` user, I answer yes to open Claude Code in an untrusted folder. Then `ccl project add` adds the project once I accept the prompt.

## Functional Requirements

- When `CheckTrusted` fails with `ErrNotTrusted`, `ccl project add` asks `Open Claude Code in {folder} to accept the trust prompt? [y/N]`. It asks only when `--json` is off and standard input and output are terminals.
- The answers `y` and `yes` (any case) mean yes. Any other answer, or end of input, fails with the trust error and opens no window.
- On yes, it opens a Terminal window through `terminal.Terminal.Open`. The command is `claude`, the working folder is the project folder, and the name is `trust-{base name}`. The window is not a registry entry.
- It runs `CheckTrusted` every 2 seconds for up to 2 minutes. When the check passes, it saves the project and prints the usual line.
- On timeout, it fails with the last trust error, which names the folder.
- `ccl` never writes `~/.claude.json`.
- With `--json`, or with no terminal, the command fails as before with no question and no window.

## Acceptance Criteria

- [ ] AC-1: the add finishes after the window makes the folder trusted
  - Given an untrusted folder, a fake terminal, a state file that turns trusted when the window opens, and the answer `y`
  - When `ccl project add` runs
  - Then the add saves the project and the fake terminal holds one `claude` window in the folder
- [ ] AC-2: the add fails when the folder never turns trusted
  - Given the same setup with a state file that never turns trusted and a short wait
  - When `ccl project add` runs
  - Then it fails with the trust error, which names the folder, and saves no project
- [ ] AC-3: no answer, `--json`, and no terminal open no window
  - Given an untrusted folder
  - When the answer is `n`, or the command runs with `--json`, or no terminal exists
  - Then the command fails with the trust error and the fake terminal holds no window

## Input Validation

- [ ] Input source: the answer line on standard input
- [ ] Allowed pattern: `y` or `yes`, any case, after trimming space
- [ ] Failure behaviour: treat any other text as no
