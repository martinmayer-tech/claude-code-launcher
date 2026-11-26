# Design - 0000035-resume-by-repo-name

## Feature
- Problem: `ccl resume {repo}` treats the argument as a folder path, so the short name that `ccl repos` lists fails.
- Adoption mode: standard-iterative
- Feature ID: 0000035-resume-by-repo-name
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a phone user, I run `ccl resume {short name}`, so that I list or resume the sessions of that repo without typing its path.
- Acceptance criteria confirmed: 4
- Constraints: ADR 0000010 (resolve never guesses). Go standard library only.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: none, a local command line tool. The folder path form keeps its existing checks. Data classification: no regulated data.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, standard library only, `go test`, GitHub Actions, build target local
- Components: cli (resolves the repo argument in `src/cli/resume.go`), resume (scope document), repos (called, unchanged)
- Data ownership: repo config and scan results belong to repos. This step writes no data.
- Deployment: single `ccl` binary
- API versioning: not applicable

## Component Paths
- src/cli/
- src/cli/docs/
- src/resume/docs/
- plan/current/
- plan/backlog/
- plan/changelog/
- docs/

## Scope
- In: resolve a short name in `ccl resume` through `repos.Resolve`, keep the path form, update the docs.
- Out: any change to `repos`, `ccl open`, `ccl close`, or `ccl list`.
- Deferred: nothing deferred.

## Assumptions
- `openRepoFolder` in `src/cli/open.go` holds the wanted rule, so `resume` reuses it - impact if wrong: the step adds a second copy of the rule.
- A path starts with `~` or `.`, or holds a `/`, as for `ccl open`. Impact if wrong: a repo named `.x` can't resolve by name.

## Risks
- A name that is also a folder in the current directory resolves as a name, not a folder. Likelihood low, impact low. A path needs a `/`, `~`, or `.` prefix, as for `ccl open`.

## Dependencies
- Upstream: `repos.Resolve`, `catalogue()`, `openRepoFolder`
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - resume by name | ravintio-implement | One small change with tests |

## Repo Instructions
- `agent-permissions.md`: the standing grants for commit, push, and PR actions.
- `grep-tests-before-moving-files.md`: grep the tests before a step moves a file. This step moves none.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 26 Nov 2026 @ 06:51 AM local
