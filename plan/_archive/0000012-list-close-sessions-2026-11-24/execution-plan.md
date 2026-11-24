# Execution Plan - List and close sessions

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000012-list-close-sessions
**Version:** 0.7.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-list-sessions.md](requirements/req-001-list-sessions.md) | List sessions with `ccl list` |
| [req-002-close-session.md](requirements/req-002-close-session.md) | Close one session with the tty check and the timeline |
| [req-003-close-all.md](requirements/req-003-close-all.md) | Close every session except the hub |
| [req-004-terminal-list-send.md](requirements/req-004-terminal-list-send.md) | List windows and type a line in the terminal adapter |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage of the module | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Supply chain | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Safety | A close types text into a tty that runs another program | Never | Test `TestReq002WrongProcessRefuses` fails if it does |
| NFR-004 | Test speed | Real timers in the close tests | 0 | The tests inject a clock |

## API Summary

`ccl list` and `ccl close` are commands, not HTTP endpoints. The component has no OpenAPI spec.

| Command | Description | Requirement |
|---------|-------------|-------------|
| `ccl list [--json]` | List sessions with their status | REQ-001 |
| `ccl close [--json] {name}` | Close one session | REQ-002 |
| `ccl close [--json] --all` | Close every session except the hub | REQ-003 |

## Data Model Summary

`sessions` owns no data. It changes registry entries through `registry.Registry.Update`. The schema is in `src/registry/docs/data-contract.md`.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Session entry | registry | `name`, `sessionId`, `tty`, `status`, `hub` | none |

## Component Interactions

```mermaid
flowchart LR
    C[cli: list.go and close.go] -->|Reconcile| G[registry]
    C -->|Close, CloseAll| S[sessions]
    S -->|List, Send, Close| T[terminal]
    S -->|List, Update| G
    S -->|ps, kill| O[operating system]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000013 | none found. | U5 |
| New test file | none found. The repo's own tests live beside the Go code. | U1 |
| Skill count, skill-text budget, size cap | none found. The run edits no skill. | none |
| Workflow job or step edit | none found. The run edits no workflow. | none |
| Reference file edit | none found. | none |

## Branch-point reads

Read from `origin/initiative/0000001-initial-build` at commit `08d8a99`.

| File | Commit read | Unit |
|------|-------------|------|
| `src/terminal/*.go` and `src/terminal/scripts/*` | 08d8a99 | U1 |
| `src/sessions/*.go` | 08d8a99 | U2 |
| `src/cli/list.go` and `src/cli/close.go` | new | U3 |
| `src/sessions/docs/*` and `src/sessions/component.yml` | 08d8a99 | U4 |
| `src/terminal/docs/*` and `src/terminal/component.yml` | 08d8a99 | U4 |
| `src/cli/component.yml` and `src/cli/docs/*` | 08d8a99 | U5 |
| `product.yml` | 08d8a99 | U5 |
| `docs/component-registry.md` | 08d8a99 | U5 |
| `docs/dependency-graph.md` | 08d8a99 | U5 |
| `docs/architecture-overview.md` | 08d8a99 | U5 |
| `docs/decisions-index.md` | 08d8a99 | U5 |

## Concurrency plan

U1 extends the terminal adapter. U2 writes the close logic. U3 writes the commands. U4 writes the component docs. U5 writes the living docs.

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/terminal/*.go`, `src/terminal/*_test.go`, `src/terminal/scripts/*` | 1 | none | none |
| U2 | none | `src/sessions/*.go`, `src/sessions/*_test.go` | 1 | none | none |
| U3 | U1, U2 | `src/cli/list.go`, `src/cli/close.go`, `src/cli/list_test.go`, `src/cli/close_test.go` | 2 | The commands call the code from U1 and U2. | none |
| U4 | U1, U2 | `src/sessions/docs/*`, `src/sessions/component.yml`, `src/terminal/docs/*`, `src/terminal/component.yml` | 2 | The docs describe the finished code. | none |
| U5 | U3, U4 | `docs/*`, `src/cli/component.yml`, `src/cli/docs/*`, `product.yml` | 3 | The living docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Claude Code exits when it reads `/exit` on its terminal input. | Every close takes the `SIGTERM` path after 15 seconds. |
| A-002 | `ps -t {tty}` lists the `claude` process of a tab. | A live session reads as ended, and the close skips `/exit`. |

## Open Questions

None.
