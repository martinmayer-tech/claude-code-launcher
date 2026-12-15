# Design - 0000134-scheduled-vulnerability-check

## Feature
- Problem: an advisory against a Go dependency shows only when a pull request opens, so an inherited failure stops each step PR.
- Adoption mode: standard-iterative
- Feature ID: 0000134-scheduled-vulnerability-check
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a maintainer, I see a failed `govulncheck` run on `main` each day, so that I fix an advisory before an initiative starts.
- Acceptance criteria confirmed: 3
- Constraints: pin each action by commit and `govulncheck` by version. Request `contents: read` only.
- Integrations: none

## Architecture Layer
- Latency target: an advisory shows within 24 hours
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication, no data. The workflow holds read-only repository access.
- Data privacy: no regulated data
- Observability: the workflow run status and the GitHub failure email
- Cost boundary: one short run a day on `macos-latest`, the runner that `go.yml` uses

## Engineering Layer
- Stack: GitHub Actions, Go from `go.mod`, `govulncheck@v1.10.0`, build target ci-only
- Components: `cli` holds a Go test that reads the workflow file. The step adds one workflow file.
- Data ownership: none
- Deployment: none
- API versioning: not applicable

## Component Paths
- .github/workflows/
- src/cli/
- docs/
- plan/

## Scope
- In: `.github/workflows/govulncheck.yml` with `schedule`, `workflow_dispatch`, and a `pull_request` trigger on its own path. A `cli` test that reads it. A living-docs line that names it.
- Out: the pack change at I-B Activate, and notifications beyond the default email
- Deferred: nothing deferred

## Assumptions
- A scheduled run starts only from the default branch - impact if wrong: the first run waits for the next merge to `main`. `workflow_dispatch` covers the gap.

## Risks
- A new advisory fails the daily run with no one watching (medium likelihood, low impact). GitHub emails the person who last edited the cron line.

## Dependencies
- Upstream: none
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - scheduled govulncheck | ravintio-implement | One workflow file, checked by its CI run |

## Repo Instructions
- `agent-permissions.md`: never merge into `main`, commit on it, or force-push. The agent may commit, push, and raise PRs elsewhere.
- `grep-tests-before-moving-files.md`: before a step moves a source file, grep the test folders for its old path. This step moves no file.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 15 Dec 2026 @ 03:32 AM GMT
