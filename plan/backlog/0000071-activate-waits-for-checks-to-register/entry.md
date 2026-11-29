---
title: "Backlog Entry: 0000071 - Activation waits for checks to register"
summary: "initiative-activate.mjs read 'no checks reported' as a failed check and stopped with a Blocked line, although every check later passed."
status: "open"
priority: "low"
theme: "initiative-tooling"
---
# Backlog Entry: 0000071 - Activation waits for checks to register

**Source feature:** none (initiative 0000063 retrospective)

**Source phase:** I-E Delivery

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-29

---

## Problem

At 16:10 on 2026-11-29, `initiative-activate.mjs --yes` opened PR #45 and ran `gh pr checks --watch` at once. GitHub had not registered any check yet, so the command printed `no checks reported` and exited 1. The script printed `Blocked: checks failed on PR #45`. Every check passed a minute later, and the coordinator merged the PR by hand.

Source: `plan/retrospectives/0000063-cli-help-and-tui-v2-initiative-2026-11-29.md`.

## Suggested Action

Retry `gh pr checks` for up to 2 minutes while it reports no checks, then watch. A test feeds the script a first `no checks reported` result and checks that it waits rather than stops. The change edits a pack script, so it belongs in RAVINTIO Zero.

## Why Deferred

The change edits a pack script, which a claude-code-launcher step must not edit.
