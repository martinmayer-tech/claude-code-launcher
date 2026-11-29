# Design - 0000050-remote-control-setting

## Feature
- Problem: `ccl open` and `ccl resume` always start Claude Code with `--remote-control`. The human wants to choose it for each project.
- Adoption mode: standard-iterative
- Feature ID: 0000050-remote-control-setting
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a ccl user, I want each project to keep a Remote Control setting, so that sessions use it only by choice.
  - US-002: As a ccl user, I run `ccl project set {name} remote-control on` or `off`, so that I change the setting for one project.
  - US-003: As a ccl user, I want `ccl open` and `ccl resume` to pass `--remote-control` only when the setting is on, so that sessions stay private.
  - US-004: As a ccl user, I want `ccl list` and `ccl project list` to show the setting, so that I see which sessions accept remote control.
- Acceptance criteria confirmed: 2
- Constraints: no new Go module, only `projects` writes the `remote-control` file
- Integrations: `cli` calls `projects`, `sessions`, and `resume`. `sessions` and `resume` write `remoteControl` to the registry.

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no auth. Local files only. The default is off. A missing, unreadable, or unknown value counts as off.
- Data privacy: no regulated data
- Observability: each failure names the project or the value that caused it
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go / go test / GitHub Actions / Build target: local
- Components: `projects` (setting and path lookup), `sessions` and `resume` (launch flag), `registry` (entry field), `cli` (command and lookup)
- Data ownership: `.../projects/{name}/remote-control` -> `projects`. `sessions.json` field `remoteControl` -> `registry`.
- Deployment: local binary
- API versioning: additive. A new subcommand and a new JSON field.

## Component Paths
- src/projects/
- src/sessions/
- src/resume/
- src/registry/
- src/cli/
- plan/current/
- plan/backlog/
- docs/
- product.yml
- ravintio-zero/

## Scope
- In: the setting file, `ccl project set`, the launch flag in `open`, `resume`, and `restore`, the registry field, and the two list views
- Out: removal of `repos.json`, the hub session, a TUI
- Deferred: none

## Assumptions
- `ccl open` takes a repo name or a folder, so the code finds the project by folder path. Impact if wrong: an unmatched project opens with Remote Control off, the safe default.
- A symbolic link can make a project path differ from the resolved folder - impact if wrong: the lookup misses a project. The lookup compares the given and the resolved path.

## Risks
- R-1: The lookup misses a project and turns Remote Control off. Likelihood low, impact low. The failure is private by default.
- R-2: An older `sessions.json` entry has no `remoteControl` field. Likelihood certain, impact low. A missing field reads as false.

## Dependencies
- Upstream: `projects` (step 1), `sessions`, `resume`, `registry`
- Downstream: step 3 changes the `open` argument and keeps the setting lookup
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - setting store | ravintio-implement | Go change with tests |
| REQ-002 - set command | ravintio-implement | Wiring change with tests |
| REQ-003 - launch follows setting | ravintio-implement | Go change with tests |
| REQ-004 - show the setting | ravintio-implement | Wiring change with tests |

## Repo Instructions
- Agent permissions: standing grants and limits for commit, push, PR, squash merge, and branch deletion.
- Grep the tests before you move a file: grep `src/*/tests` and `ravintio-zero/tests` for the old path before a move.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 27 Nov 2026 @ 02:23 AM GMT
