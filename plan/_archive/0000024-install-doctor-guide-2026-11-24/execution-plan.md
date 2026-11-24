# Execution Plan - Install, doctor, and user guide

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000024-install-doctor-guide
**Version:** 0.12.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-install.md](requirements/req-001-install.md) | `ccl install` |
| [req-002-uninstall.md](requirements/req-002-uninstall.md) | `ccl uninstall` |
| [req-003-doctor-checks.md](requirements/req-003-doctor-checks.md) | Doctor levels and system checks |
| [req-004-terminal-probes.md](requirements/req-004-terminal-probes.md) | Automation probes from three contexts |
| [req-005-user-guide.md](requirements/req-005-user-guide.md) | The user guide |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage of the module | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Supply chain | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Safety | Programs run with an argument array and no shell | 0 shell calls | A test reads the runner calls |
| NFR-004 | Clean removal | Files left after install then uninstall | 0 | A test walks the temporary HOME |

## API Summary

The commands are not HTTP endpoints. The component has no OpenAPI spec.

| Command | Description | Requirement |
|---------|-------------|-------------|
| `ccl install [--no-probe] [--json]` | Place the binary, sign it, set up the hub, and run the probes | REQ-001, REQ-004 |
| `ccl uninstall [--keep-data] [--json]` | Remove the agent, the binary, and the data | REQ-002 |
| `ccl doctor [--json]` | Run every check and report its level | REQ-003, REQ-004 |
| `ccl probe terminal --out {file}` | Hidden. List the Terminal windows and write the result | REQ-004 |

## Data Model Summary

`install` owns the binary and the probe folder. The schema notes are in `src/install/docs/data-contract.md`. The step adds no file that other components read.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Installed binary | install | path `~/.local/bin/ccl`, mode `0755` | The hub agent runs it. |
| Probe result file | install | `status`, `detail`, `fix` | none |

## Component Interactions

```mermaid
flowchart LR
    C[cli: install, uninstall, probe, doctor] -->|Install, Uninstall| I[install Installer]
    C -->|Probes| P[install probes]
    I -->|Install, Remove| A[hub Agent]
    I -->|Install| H[hub files]
    I -->|JobOpen| L[lifecycle]
    I -->|codesign| R[Runner]
    P -->|Open, Close, List| T[terminal]
    P -->|bootstrap, bootout| R
    C -->|brew, claude, pmset, defaults| R
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000025 | none found. | U1 |
| New test file | none found. The repo's own tests live beside the Go code. | U1 |
| Skill count, skill-text budget, size cap | none found. The run edits no skill. | none |
| Workflow job or step edit | none found. The run edits no workflow. | none |
| Reference file edit | none found. | none |
| Existing doctor output | `src/cli/doctor_test.go` and `src/cli/gates_test.go` read the doctor result. Update them with the new fields. | U5 |
| Existing `--help` text | `src/cli/cli_test.go` reads the command list. Update it with the new commands. | U6 |

## Branch-point reads

Read from the local initiative branch at commit `454864f`. `origin` has no `initiative/` ref.

| File | Commit read | Unit |
|------|-------------|------|
| `src/cli/doctor.go`, `src/cli/doctor_test.go` | d3ab7bf local | U5 |
| `src/cli/cli.go`, `src/cli/cli_test.go` | d3ab7bf local | U6 |
| `src/cli/component.yml`, `product.yml` | d3ab7bf local | U8 |
| `src/hub/*.go` | d3ab7bf local | U1 |
| `src/lifecycle/brew.go`, `src/lifecycle/brew_test.go` | d3ab7bf local | U3 |
| `src/install/*` | new | U1, U2, U3, U4 |
| `src/cli/install.go`, `src/cli/probe.go`, `src/cli/doctor_checks.go` | new | U5, U6 |
| `docs/*` | d3ab7bf local | U8 |

## Concurrency plan

U1 writes the installer. U2 writes the uninstaller. U3 and U4 write the probes. U5 changes the doctor. U6 writes the commands. U7 writes the guide. U8 writes the docs.

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/install/install.go` and its test | 1 | The other units use its paths. | none |
| U2 | U1 | `src/install/uninstall.go` and its test | 2 | none | none |
| U3 | U1 | `src/install/probe.go` and its test | 2 | none | none |
| U4 | U3 | `src/install/contexts.go` and its test | 3 | It builds on the probe file. | none |
| U5 | none | `src/cli/doctor.go`, `src/cli/doctor_checks.go` and their tests | 1 | none | none |
| U6 | U2, U4, U5 | `src/cli/install.go`, `src/cli/probe.go` and their tests | 4 | The commands call U2, U4, and U5. | none |
| U7 | U6 | `docs/user-guide.md` | 5 | The guide describes the finished commands. | none |
| U8 | U7 | component docs, `docs/*`, `product.yml` | 6 | The docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `claude --help` lists `remote-control` when the feature exists. | The check warns, and the human reads the fix. |
| A-002 | `NSQuitAlwaysKeepsWindows` controls Terminal window restore. | The check warns for no reason and nothing else breaks. |
| A-003 | `claude -p` runs one allowed Bash tool call. | The hub probe reports `fail` with a fix. |

## Open Questions

None.
