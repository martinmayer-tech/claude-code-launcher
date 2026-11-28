---
title: "Feature Brief - Remove the hub"
summary: "Removes the hub session, its launchd supervisor, and its skill, and cleans up old hub files at install."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Remove the hub

**Feature ID:** 0000053-remove-hub

> Built from backlog entry 0000045 by initiative 0000041 step 5. The initiative chart approved the design inputs.

## Business Goal

The hub lets the phone app launch sessions through Remote Control. The human treats that as an attack vector and wants local control only. The hub also leaves an empty Claude Code window open, and launchd reopens it within 60 seconds after the human closes it. The TUI from step 4 replaces the hub's local role.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Remove the hub code | As a launcher user, I no longer see a hub command or hub session, so that no empty window opens. | must-have | 1 |
| Clean up an old install | As a launcher user, I run `ccl install` or `ccl uninstall` and the old supervisor job and hub files go, so that nothing reopens a hub. | must-have | 1 |
| Drop the hub flag | As a launcher user, I see sessions with no hub column, and `close --all`, `snapshot`, and `update` treat every session alike, so that no session gets special handling. | must-have | 1 |
| Drop the hub checks | As a launcher user, I run `ccl doctor` and it checks nothing about the hub, so that it reports no failure for a removed part. | must-have | 1 |

## Waves

One wave. The four rows share one removal.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| hub | component-pack | removed | Gone, with its data contract for `hub-health.json`. |
| install | component-pack | existing | Removes the old supervisor job, plist, hub folder, health file, and log at install and uninstall. |
| registry | component-pack | existing | Drops the `hub` field of an entry. |
| lifecycle | component-pack | existing | Drops `IncludeHub` and the `hub` field of a snapshot session. |
| sessions | component-pack | existing | `CloseAll` no longer skips a hub. |
| cli | component-pack | existing | Drops `ccl hub`, the hub column, and the hub checks. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `hub-health.json` | none (removed) | none |
| `sessions.json` | registry | none |
| `job.json` | lifecycle | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | install | Go call | `Install` and `Uninstall` remove the legacy hub parts. |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go 1.27 |
| Runtime | go |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | go-test |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- Delete `src/hub/` and `src/cli/hub.go` with their tests and docs.
- `ccl install` and `ccl uninstall` boot out `com.ccl.hub-supervisor`, delete its plist, and delete the hub folder, `hub-health.json`, and `logs/hub-supervisor.log`.
- Remove the `hub` field from `sessions.json` entries and from `job.json` sessions.
- Remove the hub exclusion from `close --all` and `snapshot`, and the hub step from `update`.
- Remove the hub checks from `ccl doctor`, and the hub Bash probe.
- Update docs, ADR status, the component registry, and `product.yml`.

### Out of Scope
- Animated characters (step 7).
- A hub replacement for phone control.

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements, as the CI gate sets | `go tool cover` in CI |
| Safe cleanup | The cleanup deletes only the named hub paths inside the data folder | A test checks the paths |

## Constraints and Assumptions

### Constraints
- Nobody else uses `ccl` yet, so the step needs no alias and no migration for the removed command (chart decision). The changelog carries a `Breaking:` line.
- Each destructive schema change waits for human approval (Hard Limit 4).

### Assumptions
- An old `sessions.json` that holds `"hub": true` loads without error. Impact if wrong: `ccl list` fails on an old install.

## Scenario Paths

**Happy path:** The human runs `ccl install` on a Mac with the old hub. launchd holds no hub job afterwards and the data folder holds no hub files.

> The install deletes the legacy parts.

**First-run path:** The Mac never ran the hub. `ccl install` finds nothing to delete and succeeds.

> A missing job or file is no error.

**Error / sad path:** A removal fails. `ccl install` reports the exact error and exits non-zero.

> Only a missing path is ignored.

**Cross-session continuity:** An old `sessions.json` holds a hub entry. The entry loads as an ordinary session.

> The next write drops the `hub` field.

## Acceptance Criteria

- [ ] After `ccl install` on a Mac with the old hub, launchd finds no `com.ccl.hub-supervisor` job (local check).
- [ ] After the install, the data folder holds no `hub/` folder, no `hub-health.json`, and no supervisor log.
- [ ] `ccl hub` no longer exists, and `ccl list`, `ccl close --all`, `ccl snapshot`, and `ccl doctor` hold no hub handling.
- [ ] An old `sessions.json` with `"hub": true` loads.
