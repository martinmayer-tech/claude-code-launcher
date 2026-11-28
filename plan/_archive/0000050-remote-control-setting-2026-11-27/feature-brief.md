---
title: "Feature Brief - Remote Control as a per-project setting"
summary: "Makes Remote Control a setting of each project. It is off until the human turns it on."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Remote Control as a per-project setting

**Feature ID:** 0000050-remote-control-setting

## Business Goal

`ccl open` and `ccl resume` always start Claude Code with `--remote-control`. Anyone who controls the phone app can then drive every session that `ccl` opens. After this step, each project stores its own setting. The setting is off until the human turns it on.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Store the setting | As a ccl user, I want each project to keep its own Remote Control setting, so that a session opens with it only when I chose it. | must-have | 1 |
| Change the setting | As a ccl user, I run `ccl project set {name} remote-control on` or `off`, so that I change the setting for one project. | must-have | 1 |
| Open follows the setting | As a ccl user, I want `ccl open` and `ccl resume` to pass `--remote-control` only when the project setting is on, so that a session stays private by default. | must-have | 1 |
| Show the setting | As a ccl user, I want `ccl list` and `ccl project list` to show the setting, so that I see which sessions accept remote control. | should-have | 1 |

## Waves

One wave.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| projects | component-pack | existing | Owns the `remote-control` file in each project folder. Reads and sets the setting. Finds a project by its folder. |
| sessions | component-pack | existing | Passes `--remote-control` only when the request says so. Records the choice in the registry. |
| resume | component-pack | existing | Passes `--remote-control` and the `--settings` fallback only when the request says so. |
| registry | component-pack | existing | Stores a `remoteControl` field in each session entry. |
| cli | component-pack | existing | Adds `ccl project set`. Looks up the setting for `open`, `resume`, and `restore`. Shows the setting in `ccl list`. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `~/Library/Application Support/ccl/projects/{name}/remote-control` | projects | none |
| `sessions.json` field `remoteControl` | registry | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | projects | Go call | `Store.RemoteControl`, `Store.SetRemoteControl`, and `Store.ByPath` |
| cli | sessions, resume | Go call | `Request.RemoteControl` |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go |
| Testing | go test |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- The `remote-control` file in each project folder. A missing file means off.
- `ccl project set {name} remote-control on` and `off`.
- `ccl open` and `ccl resume` pass `--remote-control` only when the setting is on. `ccl restore` and `ccl snapshot` follow the same rule.
- The `remoteControl` field in each `sessions.json` entry.
- `ccl list` and `ccl project list` show the setting.

### Out of Scope
- Removal of `repos.json` and the root search (step 3).
- The hub session, which keeps its own Remote Control flag until step 5 removes it.
- A TUI (step 4).

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Safe default | A missing file, an unreadable file, or a folder with no project never turns Remote Control on | CI test with fakes |

## Constraints and Assumptions

### Constraints
- No new Go module.
- Only the `projects` component writes the `remote-control` file.
- A session that ran with Remote Control does not make the next resume use it. The project's current setting decides.

### Assumptions
- `ccl open` still takes a repo name or a folder. The code finds the project whose `path` equals the folder. A folder with no project counts as off.

## Scenario Paths

**Happy path:** The human runs `ccl project set app remote-control on`, then `ccl open ~/d/app`. The session starts with `--remote-control`.

> `ccl list` shows the session with Remote Control on.

**First-run path:** A project has no `remote-control` file.

> `ccl open` starts the session with no `--remote-control`. `ccl project list` shows off.

**Error / sad path:** The project name does not exist, the value is not `on` or `off`, or the file holds another word.

> The command fails, names the project or the value, and writes nothing. A file with another word counts as off.

**Cross-session continuity:** Each command runs in its own process.

> The setting is one file on disk, so every later process reads it. A resume follows the setting at that moment.

## Acceptance Criteria

- [ ] With the fake adapter, `ccl open` for a project with no `remote-control` file launches Claude Code without `--remote-control`.
- [ ] After the setting turns on, the next `ccl open` passes `--remote-control`.
