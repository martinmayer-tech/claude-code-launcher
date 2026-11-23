# Design - 0000004-terminal-adapter

## Feature
- Problem: `ccl` must open and close visible Terminal.app windows, and AppleScript built from user text allows injection.
- Adoption mode: standard-iterative (signal: source under `src/cli/` and one archived run)
- Feature ID: 0000004-terminal-adapter
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a step author, I call a Go interface, so that my tests open no real window
  - US-002: As an operator, I name a repo with quotes or `$()`, so that the name reaches `claude` as one argument
  - US-003: As a maintainer, I rely on one fixed script per operation, so that no user text enters AppleScript source
  - US-004: As an operator, I see a clear permission error, so that I know to grant Automation access
  - US-005: As a maintainer, I run one suite against the fake and the real Terminal, so that both behave alike
- Acceptance criteria confirmed: 6
- Constraints: Standard library only. Version baseline 0.1.0, charted minor bump. No unit test calls `osascript` or `claude`.
- Integrations: Terminal.app through `/usr/bin/osascript`

## Architecture Layer
- Latency target: deferred - recorded in scope. Every call has a 15 second default timeout.
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication. The adapter runs as the local user. Values reach AppleScript only through `argv`. Terminal runs only a `0700` launcher file in a `0700` folder. Data classification: none stored, no credentials read.
- Data privacy: no regulated data
- Observability: standard defaults. Errors return to the caller with the osascript message.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components: `terminal` - the `Terminal` interface, the AppleScript adapter, the launcher writer, and the fake
- Data ownership: `terminal` owns the launcher script files. It owns no session data.
- Deployment: a library package inside the local binary. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/terminal/
- docs/
- plan/
- ./product.yml

## Scope
- In: the `Terminal` interface, the AppleScript adapter, and the two fixed script files.
  - The launcher writer and the fake.
  - The timeout and error mapping, and the contract suite.
- Out: any `ccl` command, session state, and any other terminal emulator
- Deferred: the real-window contract run needs an Automation grant and stays human-verified. Nothing else waits.

## Assumptions
- `/usr/bin/osascript` exists on macOS - impact if wrong: the adapter returns a clear error and `ccl doctor` can report it later.
- Terminal reports a window id and a tab tty through AppleScript - impact if wrong: the human-run real suite fails and the step records it.

## Risks
- A name holds characters that break the launcher quoting - likelihood low, impact high. A test runs the launcher with hostile names and a stub `claude`.
- The real Terminal behaves differently from the fake - likelihood medium, impact medium. One contract suite runs against both, and the human records the real run.

## Dependencies
- Upstream: step 1 scaffold
- Downstream: steps 5, 7, 8, 9, and 11 of initiative 0000001 open or close windows through this component
- Approved dependencies: none (`initiative.md` lists none for step 2)

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| All requirements | ravintio-implement | Each requirement is Go code with tests and docs. |

## Repo Instructions
- `agent-permissions.md`: standing grants to commit, push, and raise PRs on any branch except `main`. The agent never merges into `main`.
- `grep-tests-before-moving-files.md`: grep every test folder for a file's old path before a move.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 23 Nov 2026 @ 01:36 AM local
