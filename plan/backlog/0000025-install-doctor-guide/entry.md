---
title: "Backlog Entry: 0000025 - Install, doctor, and user guide"
summary: "Install, doctor, and user guide"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000025 - Install, doctor, and user guide

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

The human needs one command to set the tool up and remove it, a full health check, and a guide.

## Suggested Action

Add `ccl install` and `ccl uninstall`. They cover the binary at a fixed path, signing (ad-hoc by default, or the identity in `CCL_SIGN_ID`), the hub folder, and the launch agents. Uninstall leaves nothing behind. Complete `ccl doctor` with these checks:

- Claude Code version and cask
- `claude auth status`
- Remote Control availability
- the Terminal Automation grant from each context
- a sleep assertion in `pmset -g assertions`
- the Terminal window-restore setting

 Write the user guide. It covers the security model of Remote Control, the lid-closed-on-battery limit, and recovery.

## Observable condition

An install then uninstall against a temporary HOME leaves no files behind. Each `ccl doctor --json` check reports `ok`, `warn`, or `fail`.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
