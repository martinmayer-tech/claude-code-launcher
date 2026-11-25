---
title: "Backlog Entry: 0000034 - Fast baseline command for step runs"
summary: "The P0 baseline runs the pack suite, which takes about 2 hours and which CI does not run."
status: "open"
priority: "medium"
theme: "pipeline"
---
# Backlog Entry: 0000034 - Fast baseline command for step runs

**Source feature:** 0000032-terminal-adapter-real-terminal

**Source phase:** P0

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-25

---

## Problem

P0 runs `ravintio-zero/tests/run-tests.sh` for the baseline. It has 425 files and takes about 2 hours. CI does not run it. The step stopped the run after 55 files. Source: `plan/retrospectives/0000032-terminal-adapter-real-terminal-2026-11-25.md`.

## Suggested Action

Let `product.yml` or a repo instruction name the baseline and full-suite command. For this repo it is the CI list: `go test -race ./...`, `golangci-lint run`, `gofumpt -l src`, and `scripts/file-gates.sh .`.

## Observable condition

A step's P0 baseline and P2 full suite run the named command and end in under 5 minutes.

## Why Deferred

Found during step 1 of initiative 0000031. The fix changes pack skills, outside the step's scope.
