# Design - 0000122-project-groups

## Feature
- Problem: `ccl` opens one project per command, so the human repeats it for a usual set of projects.
- Adoption mode: standard-iterative
- Feature ID: 0000122-project-groups
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I save a named list of projects, list the groups, and remove one
  - US-002: As a `ccl` user, I run `ccl open --group {group}` and each project gets a session
  - US-003: As a `ccl` user, I rename or remove a project and its groups follow
- Acceptance criteria confirmed: 2
- Constraints: macOS. Go standard library only (ADR-0000001). No TUI change and no new key.
- Integrations: none new

## Architecture Layer
- Latency target: `ccl group list` reads local files only and answers in under 1 second
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. A group name passes the project name rule before any path join. Group files have mode 0600 in a folder with mode 0700.
- Data privacy: no regulated data
- Observability: the command output names each project that fails
- Cost boundary: not constrained
- Version: 0.33.0 planned (minor bump from 0.32.1)

## Engineering Layer
- Stack: Go and GitHub Actions. Build target: local
- Components: `projects` stores the groups and updates them on rename and remove. `cli` adds the `group` command and `ccl open --group`.
- Data ownership: `projects` owns `groups/{group}`
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

Store: `groups/` sits beside `projects/`. Each file `groups/{group}` holds one project name per line, in the saved order. A write goes through a temporary file in the data folder, so no temporary file can read as a group.

Add: `ccl group add {group} {project}...` needs at least one project. It refuses a taken group name and each unknown project, names each one, and writes nothing. A project name must match a listed project exactly. A repeated name saves once.

List: `ccl group list` prints each group with its projects. A group with no project shows `(no projects)`. `--json` prints `{"groups":[{"name","projects"}]}`.

Open: `ccl open --group {group}` opens one session in each project, in order, with that project's Remote Control setting. A failure prints the project and the error, and the rest still open. Any failure gives exit 1. A group with no project gives exit 1. `--name` or a project argument with `--group` is a usage error.

Rename and remove: `Store.Rename` rewrites the name in every group, and `Store.Remove` drops it. The TUI uses the same calls, so it needs no change.

## Component Paths
- src/projects/
- src/cli/
- docs/
- plan/

## Scope
- In: the three `group` commands, `ccl open --group`, group updates, help pages, tests, and docs
- Out: any TUI change and editing a group in place
- Deferred: nothing

## Assumptions
- A human changes a group by removing and adding it. Impact if wrong: a later step adds an edit command.

## Risks
- A fault between the project rename and the group write leaves an old name in a group (likelihood low, impact low). The open reports that project and opens the rest.
- A large group opens many windows at once (likelihood low, impact low). The human chose the list.

## Dependencies
- Upstream: the `sessions` component
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - group-store | ravintio-implement | Go change in `projects`, with tests and docs |
| REQ-002 - group-command | ravintio-implement | New command in `cli`, with help pages |
| REQ-003 - open-group | ravintio-implement | Change to `ccl open` in `cli` |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 10 Dec 2026 @ 13:00 GMT
