---
title: "Backlog Entry: 0000124 - Wide project names overfill the row"
summary: "The TUI measures a project name differently from the box that draws it, so some emoji names overfill the row."
status: "open"
priority: "low"
theme: "tui"
---
# Backlog Entry: 0000124 - Wide project names overfill the row

**Source feature:** 0000119-project-rows-show-the-git-branch

**Source phase:** P2

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-10

---

## Problem

`src/tui/layout.go` measures a project name with `go-runewidth`. `lipgloss` draws the box and counts some emoji sequences as wider.

## Suggested Action

Truncate and pad the name by `lipgloss.Width`, as `cutBranch` in `src/tui/branch.go` does.

## Why Deferred

The fault predates this feature. A valid project name holds only letters, digits, dot, underscore, and hyphen, so check first whether a wide name can reach the row.
