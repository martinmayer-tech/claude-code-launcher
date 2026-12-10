---
title: "Changelog: 0000123 - Coverage gate refuses a terminal"
summary: "The coverage gate now exits at once when standard input is a terminal."
status: "active"
version: "1.0.0"
---

# Changelog (0000123-coverage-gate-refuses-a-terminal, 10 Dec 2026)

**Feature:** Coverage gate refuses a terminal
**Version:** set by the merge queue at merge
**PR:** 90

## What changed

- `scripts/coverage-gate.sh` exits 2 when standard input is a terminal. It prints a usage line to standard error. That line shows the full piped command.
- A piped call behaves as before.

## Why

A call with no pipe waited for input with no message. In step 3 of initiative 0000102, one such call held a shell for 7 minutes.

## Deviations

- The execution plan listed `docs/about.md` as a living doc to edit. The merge queue sets the version there, so the run stamped the four other living docs instead.

- The living docs unit had no failing test, so the build log records no `RED:` line for it.

## Validation results

- The new test failed before the script change and passed after it.
- CI passed on PR #90.

## Skipped phases

None.
