---
title: "Backlog Entry: 0000087 - Install stamps the release version"
summary: "A plain go build gives a binary that reports ccl dev, and ccl install copies it with no warning."
status: "open"
priority: "low"
theme: "install"
---
# Backlog Entry: 0000087 - Install stamps the release version

**Source feature:** none (initiative 0000076 delivery)

**Source phase:** I-E Delivery

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-03

---

## Problem

After the 0000076 merge, the coordinator built `ccl` with `go build` and ran `ccl install`. `ccl --version` then printed `ccl dev`. The version comes only from `-ldflags "-X .../src/cli.Version=x.y.z"`, per `src/cli/cli.go`. The coordinator rebuilt with the flag to get `ccl 0.25.0`.

## Suggested Action

Add a build script, or a `make install` target, that reads the latest release tag and passes it through `-ldflags`. `ccl install` also warns when the binary reports `dev`. A test checks the warning.

## Why Deferred

The gap showed after delivery. No initiative is active, so the change waits for the next chart.
