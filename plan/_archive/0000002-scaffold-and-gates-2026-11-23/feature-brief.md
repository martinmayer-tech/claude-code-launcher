---
title: "Feature Brief - Scaffold and quality gates"
summary: "The Go scaffold, the ccl entry point, and the macOS CI gates that every later step relies on."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Scaffold and quality gates

**Feature ID:** 0000002-scaffold-and-gates

## Business Goal

The repo holds no product yet. Later steps of initiative 0000001 run unattended and need every quality gate in place first. This step adds the Go module, the `ccl` entry point, and one macOS CI job with all gates.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Version output | As an operator, I run `ccl --version --json`, so that a script reads the version as JSON. | must-have | 1 |
| Command registration | As a step author, I add a command in its own file, so that two steps never edit one shared list. | must-have | 1 |
| Doctor skeleton | As an operator, I run `ccl doctor`, so that I see which environment checks pass. | must-have | 1 |
| Quality gates | As a maintainer, I rely on one macOS CI job, so that every unattended step passes the same gates. | must-have | 1 |

## Waves

One wave. The four features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| cli | component-pack | new | Parse arguments, register commands, print text or JSON, and run the doctor checks. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| none | none | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| none | none | none | none |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go, with the standard library only |
| Runtime | Go binary on macOS |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | `testing` from the standard library |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions on `macos-latest` |
| Build target | local |

## Scope Boundaries

### In Scope
- `product.yml`, `docs/about.md`, `go.mod`, and the `cli` component with its manifest and docs.
- The `ccl` entry point with `--version`, `--help`, and `--json`.
- A command registry that each command file joins from its own `init` function.
- A `ccl doctor` skeleton with a check registry.
- A macOS CI job with `gofumpt`, `golangci-lint`, `govulncheck`, `go test -race`, an 80% statement coverage gate, `plutil -lint`, and `osacompile`.
- Go CLI notes in `ravintio-overrides/library-standards/go/`.

### Out of Scope
- Every real command. Later steps add them.
- A Homebrew formula or any release packaging.

### Deferred
- The `plutil` and `osacompile` gates find no files today. Steps 2 and 9 add the first files, and the gates then run on them.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |

## Constraints and Assumptions

### Constraints
- The coverage standard asks for 70% branch coverage. Go reports none, so the gate uses 80% statement coverage (chart decision).
- The CI Go version comes from `go.mod` through `setup-go` (chart decision).

### Assumptions
- The `macos-latest` runner has `plutil` and `osacompile`.

## Scenario Paths

**Happy path:**

> The operator runs `ccl --version --json`. The program prints `{"version":"..."}` and exits 0.

**First-run path:**

> No state exists. `ccl doctor` reads nothing from disk and runs its checks on a clean machine.

**Error / sad path:**

> An unknown command prints a usage error and exits 2. A failed doctor check exits 1. With `--json`, the error is a JSON object on stderr.

**Cross-session continuity:**

> The scaffold stores no state. An interrupted run leaves nothing behind.

## Acceptance Criteria

- [ ] `ccl --version --json` prints the version as JSON and exits 0.
- [ ] A command file adds a command with no edit to any other file.
- [ ] `ccl doctor` runs every registered check and exits 1 if one fails.
- [ ] The macOS CI job runs every gate in the backlog entry and passes.
- [ ] Statement coverage is 80% or more.
- [ ] `go.mod` holds no third-party module.
