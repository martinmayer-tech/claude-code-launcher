# Design - 0000101-fix-the-stale-chart-link

## Feature
- Problem: a maintainer who follows the chart path in the `projects` migration proposal reaches a chart that no longer holds the cited row.
- Adoption mode: standard-iterative
- Feature ID: 0000101-fix-the-stale-chart-link
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a maintainer, I follow the path in the proposal, so that I reach the chart that approved it
- Acceptance criteria confirmed: 2. `grep -rn "plan/current-initiative" src` finds no match. The new target file exists and holds row 1 of its `## Schema changes` table.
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
- Components: `projects`, docs only
- Data ownership: `projects` -> `root` file, unchanged
- Deployment: not applicable
- API versioning: not applicable

In `src/projects/docs/migrations/proposed-projects-root-setting.md`, replace `plan/current-initiative/initiative.md` with `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md`.

## Component Paths
- src/projects/docs/
- src/projects/component.yml
- plan/

## Scope
- In: one path in the `projects` migration proposal
- Out: code changes, schema changes, the pack gap in Zero entry 0000798
- Deferred: Nothing deferred

## Assumptions
- The 0000089 archive stays at its path - impact if wrong: the link breaks again

## Risks
- The new path names the wrong chart. Likelihood low, impact low. The archived chart holds the cited row 1 (component `projects`, Kind `additive`), which a read of its `## Schema changes` table confirms.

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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 07 Dec 2026 @ 01:23 PM UTC
