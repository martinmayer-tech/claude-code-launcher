# Design - 0000010-open-session

## Feature
- Problem: The user cannot yet start a Claude Code session in a repo from `ccl`, with Remote Control on and the session recorded.
- Adoption mode: standard-iterative (signal: `plan/_archive/` holds five runs and `src/` holds their source)
- Feature ID: 0000010-open-session
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a phone user, I run `ccl open {repo}`, so that a visible window runs Claude Code with Remote Control on
  - US-002: As an operator, I open two sessions in one repo, so that each gets its own name
  - US-003: As an operator, I open a session, so that `sessions.json` records it for later commands
- Acceptance criteria confirmed: 7
- Constraints: Standard library only. Every command supports `--json`. Minor bump from 0.5.0.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. The name rule `^[A-Za-z0-9._-]+$` limited to 64 characters keeps the name safe in the window title and the argv. The terminal adapter quotes each argument.
- Data privacy: no regulated data
- Observability: standard defaults. Errors go to stderr and the exit code carries the result.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components:
  - `sessions` - checks the repo, picks the name, opens the window, records the session
  - `cli` - gains `src/cli/open.go`
- Data ownership: `registry` owns `sessions.json`. `sessions` writes it only through the registry API.
- Decisions:
  - D-1: An explicit `--name` that a registry entry holds fails with `ErrNameInUse`. Only the default name takes a suffix.
  - D-2: A repo argument with a `/` or a leading `~` or `.` is a path. Any other argument resolves through `repos.Resolve`.
  - D-3: `ccl open` does not watch the window after it opens. Step 7's resume watch covers a resume only.
  - D-4: The command always reports `awaitsTrust: true`, because no readable trust state exists (initiative decision row).
  - D-5: Step 5 leaves `ccl resume` alone. Backlog entry 0000027 holds that swap (queue item resume-uses-repo-names).
- Deployment: a local binary built with `go build`. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/sessions/
- src/cli/
- docs/
- plan/
- ./product.yml

## Scope
- In: the `sessions` component, the name rule, the folder check, `ccl open {repo} [--name {n}]`.
- Out: list and close, the resume swap, a watch after open, reading trust state, the hub flag
- Deferred: none

## Assumptions
- Claude Code accepts `--session-id`, `--name`, and `--remote-control` together - impact if wrong: the window shows a claude error. The human-verified real-window check finds it.
- A git repo holds `.git` as a folder or a file - impact if wrong: `ccl open` refuses a valid repo.

## Risks
- Two `ccl open` calls race for one default name - likelihood low, impact low. `Registry.Add` fails on a repeat, and `Open` retries with the next suffix.
- The registry write fails after the window opens - likelihood low, impact medium. `Open` closes the window.
- The session needs folder trust and nobody answers - likelihood medium, impact low. The output says so.

## Dependencies
- Upstream: steps 2, 3, and 4 (`terminal`, `registry`, `repos`)
- Downstream: steps 6, 8, and 10 read the entries that `sessions` writes
- Approved dependencies: none. From `initiative.md`.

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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 24 Nov 2026 @ 12:33 a.m. UTC
