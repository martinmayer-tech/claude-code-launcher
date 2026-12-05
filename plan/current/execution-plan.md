# Execution Plan - Install stamps the release version

**Feature:** 0000091-install-stamps-the-version
**Version:** 0.26.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-install-script.md](requirements/req-001-install-script.md) | The script installs a stamped binary |
| [req-002-dev-warning.md](requirements/req-002-dev-warning.md) | `ccl install` warns on a `dev` binary |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Security | The script passes only a checked tag to the linker | A tag outside the pattern exits 1 | The `nightly` tag test |

## Component Interactions

```mermaid
flowchart LR
    S[scripts/install.sh] -->|go build| B[ccl]
    B -->|ccl install| I[install]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000087 | none found | u1 |
| New test file | none found | u2 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/cli/install.go` | ee22f29 | u1 |
| `src/cli/help.go` | 5d9433f | u1 |
| `src/cli/warning_test.go` | new | u1 |
| `scripts/install.sh` | new | u2 |
| `src/cli/install_script_test.go` | new | u2 |
| `docs/user-guide.md` | f3aed55 | u3 |
| `src/cli/component.yml` | f3aed55 | u3 |
| `src/cli/docs/interface-contract.md` | 5d9433f | u3 |
| `src/install/docs/interface-contract.md` | ee22f29 | u3 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/cli/install.go`, `src/cli/help.go`, `src/cli/warning_test.go` | 1 | the script test needs the same package build | none |
| u2 | u1 | `scripts/install.sh`, `src/cli/install_script_test.go` | 2 | it shares the `cli` test package | none |
| u3 | u1, u2 | living docs: `docs/user-guide.md`, `src/cli/component.yml`, `src/cli/docs/interface-contract.md`, `src/cli/docs/test-coverage.md`, `src/install/docs/interface-contract.md` | 3 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | The newest tag reachable from `HEAD` is the release to report | The binary reports an older release |

## Open Questions

None.
