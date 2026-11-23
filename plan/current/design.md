# Design - 0000008-repo-catalogue

## Feature
- Problem: The phone user names a repo by a short name. `ccl` cannot yet turn that name into one local git repo or refuse.
- Adoption mode: standard-iterative (signal: `plan/_archive/` holds the step 1 run and `src/cli/` holds its source)
- Feature ID: 0000008-repo-catalogue
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As an operator, I set repo roots with `CCL_ROOTS` or a config file, so that `ccl` scans the folders that hold my repos
  - US-002: As an operator, I run `ccl repos --json`, so that I see every git repo under my roots
  - US-003: As a phone user, I give a short repo name, so that `ccl` resolves one repo or refuses and names the candidates
- Acceptance criteria confirmed: 7
- Constraints: Standard library only. Names match `^[A-Za-z0-9._-]+$`. Every command supports `--json`. Version 0.1.0 baseline, minor bump.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. Data classification: local paths only, no credentials read. The name rule blocks path separators in a name.
- Data privacy: no regulated data
- Observability: standard defaults. Errors go to stderr and the exit code carries the result.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components:
  - `repos` - the repo config, the root scan, and name resolution
  - `cli` - gains the `ccl repos` command file
- Data ownership: `repos` owns `~/.ccl/repos.json`. `cli` owns no data.
- Deployment: a local binary built with `go build`. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/repos/
- src/cli/
- docs/
- plan/
- ./product.yml

## Scope
- In: the `repos` component, the roots rule, the scan, resolution, the name rule, and `ccl repos [--json] [name]`.
- Out: a command that edits the config, a recursive scan, and opening a session
- Deferred: none

## Assumptions
- A git repo holds `.git` as a folder or a file - impact if wrong: the scan misses a repo.
- Repos sit one level below a root - impact if wrong: a nested repo has no name. The operator adds another root or an alias.

## Risks
- Two repos share a name under two roots and the user expects one - likelihood medium, impact low. Resolution reports an ambiguity and never guesses.
- A symlink in a root points outside it - likelihood low, impact low. The scan reports the link's own name and its resolved path.

## Dependencies
- Upstream: step 1 (`cli` registry)
- Downstream: steps 5 and 7 call `repos.Resolve`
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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 23 Nov 2026 @ 01:38 AM local
