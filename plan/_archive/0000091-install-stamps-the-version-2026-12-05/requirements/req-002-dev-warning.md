---
title: "Requirement: REQ-002 - dev warning"
summary: "ccl install warns when the binary reports dev, and still installs."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - dev warning

**Feature:** 0000091-install-stamps-the-version
**Source:** US-002
**Priority:** must-have

## User Story

As a developer of `ccl`, I see a warning when I install a `dev` binary, so that I know how to fix it.

## Functional Requirements

- If the version is `dev`, `ccl install` prints a warning that names `scripts/install.sh`.
- The install still completes and exits 0.
- With `--json`, the output holds the warning in a `warning` field.

## Acceptance Criteria

- [ ] AC-1: a `dev` binary warns in text and JSON
  - Given a binary whose version is `dev`
  - When the developer runs `ccl install`, with or without `--json`
  - Then the output names `scripts/install.sh` and the exit code is 0
- [ ] AC-2: a stamped binary does not warn
  - Given a binary whose version is `9.9.9`
  - When the developer runs `ccl install`
  - Then the output holds no warning
