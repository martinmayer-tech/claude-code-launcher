# Execution Plan - Standard help for every ccl command

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Version:** 0.19.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-help-pages.md](requirements/req-001-help-pages.md) | Every command answers the three help forms with a page. |
| [req-002-side-effects.md](requirements/req-002-side-effects.md) | Each page states what the command changes. |
| [req-003-run-nothing.md](requirements/req-003-run-nothing.md) | A help flag runs no command. |
| [req-004-usage-errors.md](requirements/req-004-usage-errors.md) | A usage error points to the help page. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-002 | Security | No new module | `go.mod` gains no module | `govulncheck ./...` in CI |

## API Summary

The feature adds no HTTP API. It adds help forms to the existing commands.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl help [{command} [{subcommand}]]` | Print the command list or a page | help pages |
| `ccl {command} -h`, `ccl {command} --help` | Print the page of the command | help pages |

## Data Model Summary

The feature owns no data.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| none | none | none | none |

## Component Interactions

```mermaid
flowchart LR
    Run[cli.Run] -->|help flag| Pages[help pages]
    Run -->|no help flag| Cmd[command]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000062 | none found | U-docs |
| New test file | repo-wide style test `test-0000164-req-008` does not scan Go tests | U-cli |
| Reference file edit | none found | U-docs |
| Help text and command list | `src/cli/cli_test.go` and `src/cli/guide_test.go` read the help output | U-cli |
| Usage error text | `src/cli/motion_test.go` and `src/cli/update_test.go` read the `usage` text | U-cli |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/cli/cli.go | 47d0003 | U-cli |
| src/cli/project.go | ee22f29 | U-cli |
| src/cli/open.go | aff0dd1 | U-cli |
| src/cli/close.go | ee22f29 | U-cli |
| src/cli/update.go | 6d42d35 | U-cli |
| src/cli/cli_test.go | 79351a1 | U-cli |
| src/cli/docs/interface-contract.md | ee22f29 | U-cli |
| src/cli/component.yml | ee22f29 | U-cli |
| docs/user-guide.md | ee22f29 | U-cli |
| product.yml | ee22f29 | U-cli |
| src/cli/help.go | new | U-cli |
| src/cli/help_test.go | new | U-cli |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-cli | none | `src/cli/*.go` | 1 | One package holds every page | none |
| U-docs | U-cli | `src/cli/docs/*`, `src/cli/component.yml`, `docs/*`, `product.yml` | 2 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | No command takes a value equal to `-h` or `--help` | That value shows help and does not run |
| A-002 | No test reads a usage error beyond its `usage:` text | A test needs an update |

## Open Questions

None.
