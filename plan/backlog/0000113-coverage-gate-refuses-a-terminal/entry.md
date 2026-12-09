---
title: "Backlog Entry: 0000113 - Coverage gate refuses a terminal"
summary: "scripts/coverage-gate.sh reads standard input, so a call with no pipe waits for input until someone stops it."
status: "open"
priority: "low"
theme: "tooling"
---
# Backlog Entry: 0000113 - Coverage gate refuses a terminal

**Source feature:** 0000110-clear-exited-sessions

**Source phase:** P2

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-09

---

## Problem

`scripts/coverage-gate.sh` reads the output of `go tool cover -func` from standard input. A call with no pipe waits for input with no message. In step 3 of initiative 0000102, one such call held the shell for 7 minutes (`plan/retrospectives/0000110-clear-exited-sessions-2026-12-09.md`).

## Suggested Action

If standard input is a terminal, the script prints its usage line and exits 2 at once. The usage line names the full command, `go test -coverprofile=cover.out ./... && go tool cover -func=cover.out | scripts/coverage-gate.sh`.

The check: `scripts/coverage-gate.sh < /dev/tty` exits 2 within a second, and the piped call still passes.

## Why Deferred

Found by step 3 of initiative 0000102 and filed by its retrospective, `plan/retrospectives/0000102-ccl-sessions-at-a-glance-initiative-2026-12-09.md`.
