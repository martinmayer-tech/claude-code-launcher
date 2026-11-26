# Design - 0000039-hub-supervisor-stops

## Feature
- Problem: The hub supervisor retries a failing start every 10 minutes without end, and a failed start leaves its window open.
- Adoption mode: standard-iterative
- Feature ID: 0000039-hub-supervisor-stops
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a ccl user, I want the supervisor to stop after 3 failed starts, so that it opens no windows without end.
  - US-002: As a ccl user, I run `ccl hub start`, so that the supervisor resumes.
  - US-003: As a ccl user, I want a failed start to close the window it opened, so that failures leave no windows behind.
  - US-004: As a ccl user, I read the `ccl hub ensure` output and log line, so that I know the supervisor stopped and how to fix it.
- Acceptance criteria confirmed: 4
- Constraints: no new Go module, schema version stays 1, only the hub writes `hub-health.json`
- Integrations: `hub` calls the `terminal` interface. `cli` calls `hub`.

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no auth. Local files only. `hub-health.json` holds no token and no URL.
- Data privacy: no regulated data
- Observability: the stopped state prints from `ccl hub ensure` and shows in the supervisor log line
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go / go test / GitHub Actions / Build target: local
- Components: `hub` (state, supervisor, starter), `cli` (`ccl hub ensure` and `ccl hub start`)
- Data ownership: `hub-health.json` -> `hub`
- Deployment: local binary
- API versioning: additive `stopped` value. Schema version stays 1.

## Component Paths
- src/hub/
- src/cli/
- plan/current/
- plan/backlog/
- docs/

## Scope
- In: the `stopped` state, the clear on `ccl hub start`, the window close after a failed start, the `ccl hub ensure` report
- Out: a new health command, a launchd change
- Deferred: none

## Assumptions
- A stray window of a failed `Open` shows in `List` with a `ccl:hub:` title - impact if wrong: the close finds nothing and the window stays.

## Risks
- R-1: The close finds a window that a concurrent `ccl hub start` opened a moment before. Likelihood low, impact medium. The close only touches windows that appeared after the snapshot taken before `Open`.

## Dependencies
- Upstream: `terminal` interface (`Lister`, `Close`)
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - stopped state | ravintio-implement | Go change with tests |
| REQ-002 - clear on start | ravintio-implement | Go change with tests |
| REQ-003 - failed start closes window | ravintio-implement | Go change with tests |
| REQ-004 - report stopped state | ravintio-implement | Wiring change with tests |

## Repo Instructions
- Agent permissions: standing grants and limits for commit, push, PR, squash merge, and branch deletion.
- Grep the tests before you move a file: grep `src/*/tests` and `ravintio-zero/tests` for the old path before a move.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 26 Nov 2026 @ 07:11 a.m. GMT
