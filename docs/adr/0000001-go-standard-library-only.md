---
title: "ADR 0000001: Build ccl in Go with the standard library only"
summary: "ccl uses Go and no third-party module, so supply chain risk stays low and builds stay fast."
status: "accepted"
component: "cli"
version: "0.1.0"
---
# ADR-0000001 - Build ccl in Go with the standard library only

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Component:** cli
**File:** `docs/adr/0000001-go-standard-library-only.md`
**Date:** 2026-11-22

## Context

`ccl` is a macOS command-line tool that opens Terminal windows and drives Claude Code. It runs on a personal machine with the user's login. Later steps run unattended, so a small dependency surface limits the risk they carry.

## Decision

Write `ccl` in Go and use only the standard library at runtime. Use `flag` for arguments, `encoding/json` for output, and `testing` for tests. The dev tools `gofumpt`, `golangci-lint`, and `govulncheck` run in CI and never link into the binary.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| `cobra` for commands | Familiar help and completion | Adds a module tree and a larger audit surface | The command set is small and a registry covers it. |
| `testify` for tests | Short assertions | Adds a module | Table-driven standard tests are enough. |
| Swift | Native macOS APIs | Slower CI and no Homebrew Go tooling reuse | The tool shells out to `osascript` and `claude`. |

## Affected Components

| Component | Impact |
|-----------|--------|
| cli | Fixes the language and the dependency rule. |

## Consequences

**Positive:**
- `go.mod` holds no `require` line, so `govulncheck` has little to scan.
- The binary builds with one command.

**Negative:**
- The flag package has no sub-command help layout, so the registry writes its own.

**Risks:**
- A later step may want a library. That step needs a new approval and a new ADR.

## Related ADRs

- ADR-0000002 - related-to

## Supersedes

- none

## Superseded By

- Amended by ADR-0000028 for `bubbletea`, `lipgloss`, and `bubbles`. This ADR stays in force for every other use.
