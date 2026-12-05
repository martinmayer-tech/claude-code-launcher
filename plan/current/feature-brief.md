---
title: "Feature Brief - Install stamps the release version"
summary: "An install script stamps the newest tag into ccl, and ccl install warns on a dev binary."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Install stamps the release version

**Feature ID:** 0000091-install-stamps-the-version

## Business Goal

A plain `go build` gives a binary that reports `ccl dev`, and `ccl install` copies it with no warning. After the 0000076 merge, the coordinator had to rebuild by hand to get `ccl 0.25.0`.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Install script | As a developer of `ccl`, I run one script, so that the installed binary reports the release version | should-have | 1 |
| Dev warning | As a developer of `ccl`, I see a warning when I install a `dev` binary, so that I know how to fix it | should-have | 1 |

## Scope Boundaries

### In Scope

- `scripts/install.sh`
- A warning from `ccl install` when the version is `dev`
- The user guide and component docs

### Out of Scope

- A `make install` target
- Release packaging

### Deferred

- Nothing deferred

## Acceptance Criteria

- [ ] `ccl install` from a `dev` binary prints a warning that names `scripts/install.sh`, and still installs.
- [ ] `ccl install` from a stamped binary prints no warning.
- [ ] `scripts/install.sh` installs a binary that prints the newest tag.

## Source

Backlog entry 0000087, filed 2026-12-03.
