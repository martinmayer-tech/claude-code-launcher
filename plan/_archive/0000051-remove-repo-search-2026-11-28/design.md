# Design - 0000051-remove-repo-search

## Feature
- Problem: `ccl open` and `ccl resume` search roots from `~/.ccl/repos.json`, so they open folders that nobody added as projects.
- Adoption mode: standard-iterative
- Feature ID: 0000051-remove-repo-search
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a ccl user, I run `ccl open {name}` or `ccl resume {name}` with a project name, so that `ccl` opens only projects I added.
  - US-002: As a ccl user, I see `ccl project add` named when a name has no project, so that I know the next step.
  - US-003: As a ccl user, I use `ccl project list` in place of `ccl repos`, so that one command lists my folders.
  - US-004: As a ccl user, I see `ccl doctor` report an old `~/.ccl/repos.json` as unused, so that I can delete it.
- Acceptance criteria confirmed: 2
- Constraints: no new Go module. Only `projects` writes project data. A destructive data change needs human approval.
- Integrations: `cli` calls `projects`. `sessions` and `resume` stay as they are.

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no auth. Local files only. A name never reaches a path join before it passes the project name rule.
- Data privacy: no regulated data
- Observability: each failure names the name or the file that caused it
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go / go test / GitHub Actions / Build target: local
- Components: `cli` (resolve a name through `projects`, drop `repos`, doctor check), `projects` (unchanged), `repos` (removed)
- Data ownership: `~/Library/Application Support/ccl/projects/` -> `projects`. `~/.ccl/repos.json` -> no owner. This step removes the data contract of `repos`.
- Deployment: local binary
- API versioning: breaking. `ccl repos` and the path argument of `open` and `resume` go. The changelog carries a `Breaking:` line.

## Component Paths
- src/repos/
- src/cli/
- src/projects/
- docs/
- ./product.yml
- plan/current/
- plan/backlog/
- plan/changelog/
- ravintio-zero/

## Scope
- In: remove `src/repos/` and `ccl repos`. `open` and `resume` take a project name only. Doctor reports an old `~/.ccl/repos.json`. Update docs, `product.yml`, and the cli tests.
- Out: deleting the old file, the TUI, the hub removal
- Deferred: none

## Assumptions
- Nobody uses `ccl` yet, so the step needs no alias or migration. Impact if wrong: a user loses the old short names until they add projects.
- `ccl doctor` only checks that `~/.ccl/repos.json` exists and reads none of it - impact if wrong: the criterion "no code reads `~/.ccl/`" fails. A test confines the path to one file.

## Risks
- R-1: A removed command breaks a script that calls `ccl repos`. Likelihood low, impact low. The chart accepts it and the changelog carries `Breaking:`.
- R-2: A path argument stops working for `ccl resume` and a session of an unadded folder cannot resume. Likelihood certain, impact low. The human adds the folder with `ccl project add`.

## Dependencies
- Upstream: `projects` (steps 1 and 2)
- Downstream: step 4 (the TUI) lists projects only
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - open and resume take a project name | ravintio-implement | Go change with tests |
| REQ-002 - remove repos and ccl repos | ravintio-implement | Removal with tests |
| REQ-003 - doctor reports the old file | ravintio-implement | Go change with tests |
| REQ-004 - no code reads ~/.ccl/ | ravintio-implement | Guard test |

## Repo Instructions
- Agent permissions: standing grants and limits for commit, push, PR, squash merge, and branch deletion.
- Grep the tests before you move a file: grep `src/*/tests` and `ravintio-zero/tests` for the old path before a move.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 27 Nov 2026 @ 02:37 AM GMT
