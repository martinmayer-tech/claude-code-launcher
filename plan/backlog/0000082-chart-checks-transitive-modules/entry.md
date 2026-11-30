---
title: "Backlog Entry: 0000082 - Chart checks the modules that a listed package imports"
summary: "The chart listed a package of an existing module as approved. The package imports a module that go.sum lacks."
status: "open"
priority: "low"
theme: "initiative-charting"
---
# Backlog Entry: 0000082 - Chart checks the modules that a listed package imports

**Source feature:** 0000078-tui-project-actions

**Source phase:** P2

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-30

---

## Problem

The chart of initiative 0000076 lists `charm.land/bubbles/v2` `textinput` as an approved library and says the module is already a dependency. The `textinput` package imports `github.com/atotto/clipboard`, which `go.sum` lacks. Step 2 found it when `go vet` failed with a missing `go.sum` entry. The step built a small text field instead of adding a module that the chart does not list. The retrospective is `plan/retrospectives/0000078-tui-project-actions-2026-11-30.md`.

## Suggested Action

1. Add a check to Chart-time dependency approval in `ravintio-zero/standards/roadmap-standards.md`. For each Go package that a row lists, run `go list -deps {package}` and list each module that `go.sum` lacks.
2. Record each such module as its own row in `## Dependencies`, or strike the package.

## Why Deferred

The step found it during P2 and worked around it. A change to the chart standard needs its own design.
