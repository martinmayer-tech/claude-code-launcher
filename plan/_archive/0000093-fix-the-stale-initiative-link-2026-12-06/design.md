# Design - 0000093-fix-the-stale-initiative-link

## Feature
- Problem: a maintainer who follows the chart path in the `registry` migration proposal reaches a different initiative.
- Adoption mode: standard-iterative
- Feature ID: 0000093-fix-the-stale-initiative-link
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a maintainer, I follow the path in the proposal, so that I reach the chart that approved it
- Acceptance criteria confirmed: 1. `grep -rn "plan/current-initiative" src` finds no match.
- Constraints: one path changes
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no change
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Markdown. The repo is Go with GitHub Actions CI.
- Components: `registry`, docs only
- Data ownership: `registry` -> `sessions.json`, unchanged
- Deployment: not applicable
- API versioning: not applicable

In `src/registry/docs/migrations/proposed-waiting-status.md`, replace `plan/current-initiative/initiative.md` with `plan/_archive/0000063-cli-help-and-tui-v2-initiative-2026-11-29/initiative.md`.

## Component Paths
- src/registry/docs/
- plan/

## Scope
- In: one path in the `registry` migration proposal
- Out: code changes, schema changes
- Deferred: Nothing deferred

## Assumptions
- The 0000063 archive stays at its path - impact if wrong: the link breaks again

## Risks
- The new path names the wrong chart. Likelihood low, impact low. A read of schema row 3 in the target checks it.

## Dependencies
- Upstream: none
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - archived-chart-path | ravintio-implement | one docs edit |

## Repo Instructions
- `agent-permissions.md`: standing grants to commit, push, and create PRs. Never merge into `main`.
- `grep-tests-before-moving-files.md`: not applicable, because no file moves.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 06 Dec 2026 @ 02:23 AM UTC
