---
title: "Feature Brief - Resume by short repo name"
summary: "ccl resume accepts the short repo name that ccl repos lists, and keeps the folder path form."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Resume by short repo name

**Feature ID:** 0000035-resume-by-repo-name

> Built from backlog entry 0000027 for initiative 0000031 step 2.

## Business Goal

The phone user resumes a session by typing the short repo name that `ccl repos` lists. Today `ccl resume` treats the argument as a folder path, so a short name fails with a missing folder error. The fix removes that failure for every listed repo.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Resume by repo name | As a phone user, I run `ccl resume {short name}`, so that I list or resume the sessions of that repo without typing its path. | must-have | 1 |

## Waves

One wave. The feature ships whole.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| cli | component-pack | existing | Holds `src/cli/resume.go`, which resolves the repo argument |
| resume | component-pack | existing | Holds the scope document that names the deferred swap |
| repos | component-pack | existing | Owns `repos.Resolve`. This step only calls it. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| Repo config and scan results | repos | cli (read only) |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | repos | Go call | `repos.Resolve(list, name)` through `catalogue()` |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go, standard library only |
| Testing | `go test` |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- Set `resolveRepo` in `src/cli/resume.go` to resolve a short name through `repos.Resolve`.
- Keep the folder path form for an argument that is a path.
- Update `src/resume/docs/scope.md` and the related docs.

### Out of Scope
- Any change to `repos.Resolve`, the repo config, or `ccl repos`.
- Any change to `ccl open`, `ccl close`, or `ccl list`.

### Deferred
- Nothing deferred.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Determinism | Tests use a fake repo list and run with no network | `go test ./src/cli/...` |

## Constraints and Assumptions

### Constraints
- ADR 0000010: an ambiguous name is an error. The command never guesses.

### Assumptions
- `openRepoFolder` in `src/cli/open.go` already holds the wanted rule, so `resume` reuses it.

## Scenario Paths

**Happy path:** `ccl resume myrepo` resolves to one repo and lists its sessions.

> `ccl resume myrepo` prints the sessions of the repo that `myrepo` names.

**First-run path:** No repo config exists.

> The default root applies. If no repo matches, the command exits non-zero and says that no repo matches.

**Error / sad path:** The name is ambiguous or matches nothing.

> An ambiguous name exits non-zero and names each candidate. An unknown name exits non-zero and says no repo matches.

**Cross-session continuity:** The command reads state and writes none before it resumes.

> A failure while it resolves the name leaves no window and no registry entry.

## Acceptance Criteria

- [ ] With a fake repo list, `ccl resume {short name}` lists the sessions of the matching repo.
- [ ] An ambiguous name exits non-zero and names the candidates.
- [ ] A name with no match exits non-zero and says that no repo matches.
- [ ] An argument that holds a `/` still resolves as a folder path.
