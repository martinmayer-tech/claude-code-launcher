# Design - 0000037-hub-reads-update-status

## Feature
- Problem: `ccl hub start` reads `update-status.json`, but `lifecycle` writes `update.json`, so the hub never shows the update status.
- Adoption mode: standard-iterative
- Feature ID: 0000037-hub-reads-update-status
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a ccl developer, I take the status file path from `lifecycle`, so that the hub and the job cannot drift apart.
  - US-002: As a ccl user, I run `ccl hub start`, so that I see the result of the last update.
  - US-003: As a ccl developer, I read the hub docs, so that they name the file that `lifecycle` writes.
- Acceptance criteria confirmed: 3
- Constraints: no new Go module, no schema change, the hub never writes the status file
- Integrations: `cli` calls `lifecycle.StatusPath`

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no auth. Local files only. The status file holds no token and no URL (lifecycle scrubs it).
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go / go test / GitHub Actions / Build target: local
- Components: `lifecycle` (exports `StatusPath`), `cli` (wires the hub starter), `hub` (docs and tests only)
- Data ownership: `update.json` -> `lifecycle`. The hub reads it and never writes it.
- Deployment: local binary
- API versioning: not applicable. The export is additive.

## Component Paths
- src/lifecycle/
- src/cli/
- src/hub/
- plan/current/
- plan/backlog/
- docs/

## Scope
- In: `lifecycle.StatusPath`, the `cli` wiring, the test file names, the hub docs and manifest text
- Out: a change to the status schema, a readable summary of the status text
- Deferred: a readable summary line in place of raw JSON. It blocks nothing.

## Assumptions
- `hub` and `cli` may import `lifecycle` - impact if wrong: the build fails with an import cycle.

## Risks
- R-1: The hub prints indented JSON, which reads poorly. Likelihood high, impact low. The quirks doc records it.

## Dependencies
- Upstream: `lifecycle` owns the file
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - shared status path | ravintio-implement | Small Go export with a test |
| REQ-002 - hub shows the status | ravintio-implement | Wiring change with a fakes test |
| REQ-003 - correct docs | ravintio-implement | Doc and manifest text |

## Repo Instructions
- Agent permissions: standing grants and limits for commit, push, PR, squash merge, and branch deletion.
- Grep the tests before you move a file: grep `src/*/tests` and `ravintio-zero/tests` for the old path before a move.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 26 Nov 2026 @ 06:50 a.m. GMT
