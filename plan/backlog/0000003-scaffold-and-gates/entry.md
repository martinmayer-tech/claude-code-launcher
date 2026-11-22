---
title: "Backlog Entry: 0000003 - Scaffold and quality gates"
summary: "Scaffold and quality gates"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000003 - Scaffold and quality gates

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

The repo holds no product yet. There is no `product.yml`, no Go module, no CI build job, and no quality gates. Later steps run unattended and need every gate in place first.

## Suggested Action

Add `product.yml` (id `claude-code-launcher`, `versionPolicy: max-component-version`, `releaseSize: medium`). Add a Go module with no third-party dependencies and a `ccl` entry point. Every command supports `--json`. Commands register from their own files, so later steps add a file rather than edit a shared list. Add a `cli` component with `component.yml` and `docs/`. Add a `ccl doctor` skeleton that later steps extend. Add a macOS CI job that runs `gofumpt`, `golangci-lint`, `govulncheck`, `go test -race`, an 80% statement coverage gate, `plutil -lint`, and `osacompile` on every AppleScript file. Write the Go CLI notes in `ravintio-overrides/library-standards/go/`.

## Observable condition

`ccl --version --json` prints the version as JSON. The macOS CI job passes with every gate listed above.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
