---
title: "Backlog Entry: 0000028 - Pass a timeout to background suite runs"
summary: "Pass a timeout to background suite runs"
status: "open"
priority: "medium"
theme: "pipeline"
---
# Backlog Entry: 0000028 - Pass a timeout to background suite runs

**Source feature:** 0000012-list-close-sessions

**Source phase:** P0

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-24

---

## Problem

A background command stops after 10 minutes unless the caller passes a longer `timeout`. The P0 baseline run and the first P3 clean-clone run of step 6 both stopped at that limit. The pack suite needs about 25 minutes. Each stop cost a rerun and about 10 minutes.

## Suggested Action

Make step 15 of Discovery Start Actions in `ravintio-zero/skills/ravintio-orchestrator/references/orchestrator-p0-start-actions.md` say to pass a background `timeout` of 7200000 for the suite run. Give `ravintio-validate-and-accept` the same sentence for its clean-clone run.

## Why Deferred

The change edits pack skill files, and an initiative step edits none of them.
