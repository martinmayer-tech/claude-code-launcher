---
title: "Feature Brief - Project add saves config only"
summary: "ccl project add saves the project and opens no window. ccl open starts the session."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Project add saves config only

**Feature ID:** 0000077-project-add-config-only

## Business Goal

`ccl project add` opens a Terminal window for each project it saves. On 2026-11-30 the human added 14 projects and got 14 windows. The step makes `add` save the project and nothing else. `ccl open {project}` stays the command that starts a session.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Add saves config only | As a launcher user, I run `ccl project add {path}`, so that the project lands on disk and no window opens. | must-have | 1 |
| Next-step hint | As a launcher user, I read the name of the next command in the success line, so that I know how to start a session. | must-have | 1 |

## Waves

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | Both features | The new test passes, the docs match, and CI is green |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| cli | component-pack | existing | `project add` drops the open call. The help pages and the component docs drop the window. |
| projects | component-pack | existing | The interface contract states that add opens no window. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `projects/{name}/` | projects | cli (through the store) |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | projects | Go call | `CheckTrusted` and `Store.Add`. The step drops the call from `cli` to `sessions.Opener.Open` in this command. |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go 1.27 |
| Runtime | none |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | `go test` |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- `runProjectAdd` checks trust, saves the project, and prints the new success line.
- The help pages, the `project` summary, the contract, and the user guide drop the window.
- A test runs `project add` with a fake session backend and sees no `Open` call.
- A `Breaking:` changelog line.

### Out of Scope
- A flag or alias that restores the old behaviour. Nobody else uses `ccl` yet.
- Changes to `ccl open`.

### Deferred
- Nothing deferred.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Windows opened by `project add` | 0 | A test with a fake session backend sees no `Open` call |

## Constraints and Assumptions

### Constraints
- The success line reads `Added project {name} ({path}). Run 'ccl open {name}' to start a session.` and the exit code is 0.

### Assumptions
- No script depends on the `sessionId` and `windowId` keys of the `project add` JSON output.

## Scenario Paths

**Happy path:** The human runs `ccl project add ~/code/demo`. The trust check passes, the command saves the project, and the success line names `ccl open demo`. No window opens.

> The human runs `ccl project add ~/code/demo`. The project is on disk and no window opens.

**First-run path:** The first project add on a new install creates the projects folder and saves the project. No window opens.

> The store creates its folder on first write, as before.

**Error / sad path:** The trust check fails, the name is invalid, or the store cannot write. The command exits with the same error as before and saves nothing.

> Unchanged. The open failure message `openFailed` no longer applies.

**Cross-session continuity:** The save is the only write. An interruption leaves either no project or a whole one.

> No new state.

## Acceptance Criteria

- [ ] A test runs `project add` with a fake session backend and sees no `Open` call.
- [ ] The success line reads `Added project {name} ({path}). Run 'ccl open {name}' to start a session.` and the exit code is 0.
- [ ] The `project add` page, the `project` page, and the `ccl --help` line say that add opens no window.
- [ ] `src/projects/docs/interface-contract.md` states that add opens no window.
- [ ] The changelog holds a `Breaking:` line.
