---
title: "Requirement: REQ-001 - install script"
summary: "scripts/install.sh builds ccl with the newest tag as its version and installs it."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - install script

**Feature:** 0000091-install-stamps-the-version
**Source:** US-001
**Priority:** must-have

## User Story

As a developer of `ccl`, I run one script, so that the installed binary reports the release version.

## Functional Requirements

- `scripts/install.sh` reads the newest tag of its own repo with `git describe --tags --abbrev=0`.
- The script drops a leading `v`, builds `ccl` with `-ldflags`, and runs `ccl install` with the script's arguments.
- If the repo has no tag, or the tag is not a version, the script exits non-zero and installs nothing.

## Acceptance Criteria

- [ ] AC-1: the installed binary prints the newest tag
  - Given a repo whose newest tag is `v9.9.9`
  - When the developer runs `scripts/install.sh --no-probe` from another folder
  - Then `~/.local/bin/ccl --version` prints `ccl 9.9.9`
- [ ] AC-2: a repo with no tag installs nothing
  - Given a repo with no tag
  - When the developer runs the script
  - Then it exits non-zero, names `git fetch --tags`, and writes no binary
- [ ] AC-3: a tag that is not a version installs nothing
  - Given a repo whose newest tag is `nightly`
  - When the developer runs the script
  - Then it exits non-zero, names the tag, and writes no binary

## Input Validation

- [ ] Input source: the tag name from git
- [ ] Allowed pattern: `v?N.N.N`, with an optional suffix of letters, digits, `.`, `+`, and `-`
- [ ] Failure behaviour: exit 1 before the build
