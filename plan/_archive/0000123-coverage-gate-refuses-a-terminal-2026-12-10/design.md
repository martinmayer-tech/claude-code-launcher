# Design - 0000123-coverage-gate-refuses-a-terminal

## Feature
- Problem: a developer who runs `scripts/coverage-gate.sh` with no pipe waits with no message.
- Adoption mode: standard-iterative
- Feature ID: 0000123-coverage-gate-refuses-a-terminal
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a developer, I run the gate with no pipe, so that I see the full command at once.
- Acceptance criteria confirmed: 2
- Constraints: the piped call in CI keeps its behaviour
- Integrations: none

## Architecture Layer
- Latency target: a terminal call exits within 1 second
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication, no data
- Data privacy: no regulated data
- Observability: the usage line on standard error
- Cost boundary: not constrained

## Engineering Layer
- Stack: Bash script, Go 1.x test with the standard library, GitHub Actions on macOS, build target local
- Components: `cli` holds the test for the gate script
- Data ownership: none
- Deployment: none
- API versioning: not applicable

## Component Paths
- scripts/
- src/cli/
- docs/

## Scope
- In: a `[ -t 0 ]` check, a usage line on standard error with the full piped command, and exit code 2
- Out: the threshold rule, the CI workflow, and a timeout for a pipe that never closes
- Deferred: nothing deferred

## Assumptions
- A macOS test can give the script a terminal through `/usr/bin/script` - impact if wrong: the test needs another standard-library route.

## Risks
- A pipe that never closes still waits (low likelihood, low impact).

## Dependencies
- Upstream: none
- Downstream: the coverage step in `.github/workflows/go.yml`
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - terminal refusal | ravintio-implement | One script change with one test |

## Repo Instructions
- `agent-permissions.md`: never merge into `main`, commit on it, or force-push. The agent may commit, push, and raise PRs elsewhere.
- `grep-tests-before-moving-files.md`: before a step moves a source file, grep the test folders for its old path. This step moves no file.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 10 Dec 2026 @ 12:59 PM GMT
