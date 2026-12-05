---
title: "Backlog Entry: 0000094 - Two component manifests point at plan/current"
summary: "The resume and terminal manifests name plan/current as their domain knowledge path, and ship removes that folder."
status: "open"
priority: "low"
theme: "docs"
---
# Backlog Entry: 0000094 - Two component manifests point at plan/current

**Source feature:** 0000090-project-names-from-path

**Source phase:** P4

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-05

---

## Problem

`src/resume/component.yml` and `src/terminal/component.yml` set `domainKnowledgePath: "plan/current"`. Ship archives and removes that folder after each run, so the path leads nowhere. The retrospective `plan/retrospectives/0000090-project-names-from-path-2026-12-05.md` names this entry.

## Suggested Action

Point each field at the archive folder of the run that last described the component. A check fails any manifest that names `plan/current`.

## Why Deferred

The step covers project names. These two manifests belong to other components.
