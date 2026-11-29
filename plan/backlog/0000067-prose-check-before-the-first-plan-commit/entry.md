---
title: "Backlog Entry: 0000067 - Run the prose check before the first plan commit"
summary: "The commit hook rejected four plan documents on their first commit, and each rejection cost a rewrite and a retry."
status: "open"
priority: "low"
theme: "pipeline"
---
# Backlog Entry: 0000067 - Run the prose check before the first plan commit

**Source feature:** 0000064-standard-cli-help

**Source phase:** P0

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-29

---

## Problem

In step 1 of initiative 0000063, the pre-commit prose check blocked four plan documents on their first commit: `discovery.md`, `feature-brief.md`, `design.md`, and `req-003-run-nothing.md`. The causes were a passive phrase and one sentence of 27 words. Each block cost one edit and one retry. The commit subject limit of 72 characters blocked one more commit.

## Suggested Action

Add a line to the P0 and P1 steps of the orchestrator and plan skills. It tells the agent to run `node ravintio-zero/scripts/prose-check.mjs check --files {file}` after each write and before the commit.

## Why Deferred

The fix edits pack skills. A step that builds a feature must not edit pack files. Source: retrospective `plan/retrospectives/0000064-standard-cli-help-2026-11-29.md`.
