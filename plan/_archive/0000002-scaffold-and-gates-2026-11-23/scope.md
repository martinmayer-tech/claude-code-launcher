---
title: "Scope - Scaffold and quality gates"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Scaffold and quality gates

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Version:** 0.1.0

## In Scope

- `product.yml` with id `claude-code-launcher`, policy `max-component-version`, and release size `medium`.
- `docs/about.md` with the baseline version `0.0.0`.
- A Go module with no third-party dependency, and the `ccl` entry point.
- The `cli` component with `component.yml` and `docs/`.
- The `--version`, `--help`, and `--json` flags.
- The command registry and the `ccl doctor` skeleton with its check registry.
- A macOS CI workflow with `gofumpt`, `golangci-lint`, `govulncheck`, `go test -race`, an 80% statement coverage gate, `plutil -lint`, and `osacompile`.
- Go CLI notes in `ravintio-overrides/library-standards/go/`.

## Out of Scope

- Every real command.
- A Homebrew formula or any release packaging.

## Deferred

- The `plutil` and `osacompile` gates find no file today. Steps 2 and 9 add the first files, and the gates then run on them.
