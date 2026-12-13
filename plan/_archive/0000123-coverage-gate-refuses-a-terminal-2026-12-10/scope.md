---
title: "Scope - Coverage gate refuses a terminal"
summary: "The boundaries of the terminal refusal."
status: "active"
version: "0.1.0"
---
# Scope - Coverage gate refuses a terminal

**Feature:** 0000123-coverage-gate-refuses-a-terminal
**Version:** 0.32.2

## In Scope

- A terminal check in `scripts/coverage-gate.sh`, with a usage line and exit code 2
- One test for the terminal call

## Out of Scope

- The threshold rule and the CI workflow
- A timeout for a pipe that never closes

## Deferred

Nothing deferred.
