# Design - 0000049-project-config

## Feature
- Problem: `ccl open` accepts any folder under a search root, whether or not Claude Code trusts it. `ccl` has no list of projects that the human added on purpose.
- Adoption mode: standard-iterative
- Feature ID: 0000049-project-config
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a ccl user, I run `ccl project add {path}`, so that `ccl` knows a folder that Claude Code trusts.
  - US-002: As a ccl user, I want `ccl project add` to refuse an untrusted folder, so that `ccl` never opens one.
  - US-003: As a ccl user, I run `ccl project list`, so that I see each project and its folder.
  - US-004: As a ccl user, I run `ccl project remove {name}`, so that `ccl` forgets a project and keeps the folder.
- Acceptance criteria confirmed: 3
- Constraints: no new Go module, only `projects` writes the projects folder, nothing writes `~/.claude.json`
- Integrations: `cli` calls `projects` and `sessions`. `projects` reads `~/.claude.json`.

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no auth. Local files only. The trust check fails closed. It reads `~/.claude.json` and copies no token or other value out of it.
- Data privacy: no regulated data. The project folder holds a folder path only.
- Observability: each failure names the file, the key, or the name that caused it
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go / go test / GitHub Actions / Build target: local
- Components: `projects` (new: trust check and project store), `cli` (`ccl project` commands)
- Data ownership: `~/Library/Application Support/ccl/projects/{name}/` -> `projects`
- Deployment: local binary
- API versioning: additive. A new command and a new data store.

## Component Paths
- src/projects/
- src/cli/
- plan/current/
- plan/backlog/
- docs/
- product.yml
- ravintio-zero/

## Scope
- In: the three `ccl project` commands, the trust check, the `projects` store, the first session after an add, and the docs that define a project
- Out: the Remote Control setting, removal of `repos.json`, a TUI
- Deferred: none

## Assumptions
- `~/.claude.json` holds a `projects` object keyed by folder path. Each value has a boolean `hasTrustDialogAccepted` - impact if wrong: the check fails closed and `ccl project add` refuses every folder.
- A symbolic link can make a folder path differ from its key in `~/.claude.json` - impact if wrong: the check refuses a trusted folder. The check tries the given path and the resolved path.

## Risks
- R-1: Claude Code changes the layout of `~/.claude.json`. Likelihood medium, impact medium. The check fails closed and names the key, so the failure is visible and safe.
- R-2: A project name with a path separator reaches a path join. Likelihood low, impact high. The name rule `^[A-Za-z0-9._-]+$` rejects it before any join.

## Dependencies
- Upstream: `sessions` (`Opener.Open`), `registry` (`DefaultDir`)
- Downstream: steps 2 and 3 of initiative 0000041 read the store
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - trust check | ravintio-implement | Go change with tests |
| REQ-002 - project store | ravintio-implement | Go change with tests |
| REQ-003 - project commands | ravintio-implement | Wiring change with tests |

## Repo Instructions
- Agent permissions: standing grants and limits for commit, push, PR, squash merge, and branch deletion.
- Grep the tests before you move a file: grep `src/*/tests` and `ravintio-zero/tests` for the old path before a move.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 27 Nov 2026 @ 02:10 AM GMT
