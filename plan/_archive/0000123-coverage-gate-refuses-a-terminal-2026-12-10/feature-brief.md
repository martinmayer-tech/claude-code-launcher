---
title: "Feature Brief - Coverage gate refuses a terminal"
summary: "scripts/coverage-gate.sh fails at once when standard input is a terminal."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Coverage gate refuses a terminal

**Feature ID:** 0000123-coverage-gate-refuses-a-terminal

## Business Goal

`scripts/coverage-gate.sh` reads the output of `go tool cover -func` from standard input. A call with no pipe waits with no message, and one such call held a shell for 7 minutes. The call must fail at once and name the full command.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Terminal refusal | As a developer, I run the gate with no pipe, so that I see the full command at once | must-have | 1 |

## Stack

Bash script, with a Go test in `src/cli/`. CI runs on `macos-latest`.

## Scope Boundaries

### In Scope

- A `[ -t 0 ]` check that prints a usage line to standard error and exits 2

### Out of Scope

- The threshold rule and the CI workflow
- A timeout for a pipe that never closes

### Deferred

- Nothing deferred

## Acceptance Criteria

- [ ] With standard input on a terminal, the script prints the usage line and exits 2 within a second.
- [ ] A piped call still passes.
