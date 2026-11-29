---
title: "Feature Brief - Standard help for every ccl command"
summary: "Gives every ccl command help flags and a help page that states what the command changes."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Standard help for every ccl command

**Feature ID:** 0000064-standard-cli-help

## Business Goal

On 2026-11-29 `ccl project add` opened a Terminal window that its help text never mentioned. No `ccl` command answers `--help`. Each command reports an unknown flag or a usage error. Every command now answers `--help`, `-h`, and `help {command}` with a page that states what the command changes.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Help flags | US-001: As a launcher user, I run `ccl {command} --help` or `ccl help {command}`, so that I read how the command works before it runs. | must-have | 1 |
| Side effects | US-002: As a launcher user, I read what a command changes on its help page, so that no window opens or closes by surprise. | must-have | 1 |
| Run nothing | US-003: As a launcher user, I add a help flag to any call, so that the command shows help and does nothing else. | must-have | 1 |
| Usage errors | US-004: As a launcher user, I see one short message and a pointer to the help page after a usage error, so that I find the fix. | should-have | 1 |

## Waves

One wave.

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | All four features | CI is green and the two observable conditions have tests |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| cli | component-pack | existing | Help pages, help dispatch, and the usage error pointer |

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
| Language | Go 1.27 |
| Runtime | go |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | go test |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- A help page for every registered command, hidden commands included.
- The `-h`, `--help`, and `help {command}` forms, and `help` pages for the `project` subcommands.
- The usage error pointer on stderr.
- The interface contract and the user guide.

### Out of Scope
- A new Go module. The step uses the standard library.
- Shell completion and man pages.
- Colour in help output.

### Deferred
- Help text for the TUI keys. The TUI has its own footer.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Latency | Help prints with no terminal query | A unit test runs help with a buffer, not a terminal |
| Coverage | At least 80% | `scripts/coverage-gate.sh 80` in CI |

## Constraints and Assumptions

### Constraints
- Help goes to stdout and exits 0. A usage error goes to stderr and exits 2.
- `--json` keeps its meaning. `ccl --json --help` prints the command list as JSON, as it does today.

### Assumptions
- A help flag anywhere after the command name means help. No command takes a value that equals `-h` or `--help`.

## Scenario Paths

**Happy path:** The human runs `ccl project add --help` and reads the usage line, the flags, an example, and the new Terminal window. The command adds no project and opens no window.

> The human runs `ccl project add --help` and reads a page that names the new Terminal window. Nothing runs.

**First-run path:** With no projects or sessions, every help page prints the same text. Help reads no state.

> Help reads no state, so a machine with no projects prints the same pages.

**Error / sad path:** `ccl help nothing` and `ccl nothing` print one message and `Run 'ccl --help'` to stderr and exit 2.

> An unknown command or help topic prints one message and the pointer, and exits 2.

**Cross-session continuity:** Help writes nothing, so no state is at risk.

> Help changes no state.

## Acceptance Criteria

- [ ] A table test runs `--help`, `-h`, and `help {command}` for every registered command, checks exit 0, and checks that no command runs.
- [ ] A test checks that the `project add` page names the new Terminal window.
- [ ] A usage error prints one message and `Run 'ccl {command} --help'` to stderr, and exits 2.
