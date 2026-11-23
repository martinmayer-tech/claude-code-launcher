---
title: "Feature Brief - Repo catalogue"
summary: "A repos component that finds local git repos and resolves a short name to exactly one of them."
status: "approved"
version: "0.2.0"
---
# Feature Brief - Repo catalogue

**Feature ID:** 0000008-repo-catalogue

## Business Goal

The phone user names a repo by a short name. `ccl` must turn that name into one local git repo, or refuse. A wrong guess would open Claude Code in the wrong project, so the catalogue never guesses.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Repo config | As an operator, I set repo roots with `CCL_ROOTS` or a config file, so that `ccl` scans the folders that hold my repos. | must-have | 1 |
| Repo scan | As an operator, I run `ccl repos --json`, so that I see every git repo under my roots. | must-have | 1 |
| Name resolution | As a phone user, I give a short repo name, so that `ccl` resolves it to exactly one repo or refuses and names the candidates. | must-have | 1 |

## Waves

One wave. The three features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| repos | component-pack | new | Own the repo config, scan the roots, and resolve a name to one repo. |
| cli | component-pack | existing | Register `ccl repos` and print its result. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `~/.ccl/repos.json` | repos | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | repos | Go package call | `repos.Load`, `repos.Roots`, `repos.Scan`, and `repos.Resolve` |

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
- The `repos` component with its manifest, data contract, and docs.
- Roots from `CCL_ROOTS`, then the config file, then the default `~/d`.
- A scan of each root for folders that hold `.git`.
- Resolution by exact name, then by unique prefix. An ambiguous or unknown name fails.
- The name rule `^[A-Za-z0-9._-]+$`.
- `ccl repos [--json] [name]`.

### Out of Scope
- A command that edits the config file. The operator edits the file by hand.
- A recursive scan below the first level of a root.
- Opening a session. Step 5 calls `repos.Resolve`.

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Safety | A name never resolves by guess | An ambiguous prefix test fails the build if it resolves |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- The command file lives in `src/cli/` and registers from `init` (ADR-0000002).
- The `repos` package imports no other component, so `cli` depends on `repos` and never the reverse.

### Assumptions
- A git repo holds `.git` as a folder, or as a file when it is a worktree.
- Repos sit one level below a root.

## Scenario Paths

**Happy path:**

> The operator runs `ccl repos --json`. The program prints each repo under the roots as a name and a path. `ccl repos cat` prints the one repo whose name starts with `cat`.

**First-run path:**

> No config file exists. The roots default to `~/d`. A missing root yields no repos and no error.

**Error / sad path:**

> An ambiguous prefix exits non-zero and names every candidate. An unknown name exits non-zero. A config file with bad JSON or an invalid name exits non-zero and names the file.

**Cross-session continuity:**

> The catalogue only reads state. An interrupted run leaves nothing behind.

## Acceptance Criteria

- [ ] `ccl repos --json` lists the git repos under the roots.
- [ ] `CCL_ROOTS` overrides the config roots, and the config roots override the default `~/d`.
- [ ] An exact name wins over a longer name that shares its prefix.
- [ ] A unique prefix resolves to its repo.
- [ ] An ambiguous prefix exits non-zero and names the candidates.
- [ ] `ccl` refuses a name outside `^[A-Za-z0-9._-]+$`.
- [ ] Statement coverage is 80% or more.
