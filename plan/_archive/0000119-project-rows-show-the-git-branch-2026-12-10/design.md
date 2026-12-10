# Design - 0000119-project-rows-show-the-git-branch

## Feature
- Problem: the human can't see the branch of a project without a shell.
- Adoption mode: standard-iterative
- Feature ID: 0000119-project-rows-show-the-git-branch
- Version: 0.33.0 planned (minor bump from 0.32.1). The merge queue sets the released version.
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As the human, I read the branch on each project row, so that I open no shell.
  - US-002: As the human, I read the branch in `ccl project list`, so that I get the same view in text.
- Acceptance criteria confirmed: 3
- Constraints: no new key, no new dependency, and the UI loop never waits on `git`.
- Integrations: the `git` binary on the `PATH`.

## Architecture Layer
- Latency target: each `git` call ends within 2 seconds.
- Availability target: deferred, recorded in scope. `ccl` is a local tool.
- Scalability target: one `git` process per project, run at the same time, every 10 seconds.
- Security: `git` reads folders the human added. `ccl` passes `-c core.fsmonitor=false`, so a repository setting starts no monitor command.
- Data privacy: no regulated data. `ccl` stores nothing.
- Observability: standard defaults.
- Cost boundary: not constrained.

## Engineering Layer
- Stack: Go, Bubble Tea v2, GitHub Actions. Build target: local.
- Components: `cli` runs `git`. `tui` draws the result.
- Data ownership: no change.
- Deployment: one binary.
- API versioning: `ccl project list --json` only adds fields.

Details:

- `Backend.GitStates(paths []string) map[string]GitState` returns one entry for each folder with a branch. `GitState` holds `Branch` and `Dirty`.
- The `cli` backend runs `git -C {path} status --porcelain=v2 --branch --untracked-files=no` with a 2-second timeout.
- Before `-C`, it passes `--no-optional-locks` and `-c core.fsmonitor=false`. A poll then takes no index lock that could block the human's own `git`.
- It removes `GIT_DIR`, `GIT_WORK_TREE`, and `GIT_INDEX_FILE` from the environment, so `-C` picks the repository.
- The TUI reads after each full load and then every 10 seconds, in a command. A new read replaces the old map.
- The branch follows the name in the dim colour, then `*` when dirty. The row shows `main *`. A long branch shortens with `…`, and the name keeps priority.

## Component Paths
- src/cli/
- src/tui/
- docs/

## Scope
- In: the TUI row, the `BRANCH` column, the JSON fields, the help page, and the living docs.
- Out: ahead and behind counts, untracked files, and any new key.
- Deferred: nothing.

## Assumptions
- `git` sits on the `PATH` - if not, every row shows no branch.

## Risks
- A repository with a filter setting can run that command during `git status`. Likelihood low, impact high. Projects are folders the human already trusts in Claude Code.
- A large repository can pass 2 seconds. Likelihood low, impact low: the row shows no branch.

## Dependencies
- Upstream: `git`.
- Downstream: none.
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - git-states-and-list-column | ravintio-implement | TDD in `cli` |
| REQ-002 - branch-on-project-rows | ravintio-implement | TDD in `tui` |

## Repo Instructions
- `agent-permissions.md`: commit, push, and raise PRs on any branch except `main`. Never force-push.
- `grep-tests-before-moving-files.md`: grep test folders before a file moves. This feature moves no file.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 10 Dec 2026
