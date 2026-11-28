---
title: "Backlog Entry: 0000061 - Resume resolves repo names"
summary: "ccl resume takes a folder path only, because nothing swaps in the repos lookup yet."
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000061 - Resume resolves repo names

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-24

---

## Problem

`ccl resume {repo}` treats `{repo}` as a folder path. Step 7 left the variable `resolveRepo` in `src/cli/resume.go` for step 4 to replace, and `src/resume/docs/scope.md` says so. Step 4 merged without the swap. The phone user can't resume by the short repo name that `ccl repos` lists.

## Suggested Action

Set `resolveRepo` in `src/cli/resume.go` to a function that calls `repos.Resolve` over the configured roots. Keep the path form as a fallback for an argument that holds a `/`. Update `src/resume/docs/scope.md`.

## Observable condition

With a fake repo list, `ccl resume {short name}` lists the sessions of the matching repo. An ambiguous name exits non-zero and names the candidates.

## Why Deferred

Steps 4 and 7 ran in parallel, so neither could wire the other's code.
