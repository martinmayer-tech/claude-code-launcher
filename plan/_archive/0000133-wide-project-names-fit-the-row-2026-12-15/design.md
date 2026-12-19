# Design - 0000133-wide-project-names-fit-the-row

## Feature
- Problem: entry 0000124 says a wide emoji name could overfill a project row.
- Adoption mode: standard-iterative
- Feature ID: 0000133-wide-project-names-fit-the-row
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a maintainer, I see why no code ships, so that the backlog holds no false defect.
- Acceptance criteria confirmed: 1
- Constraints: the chart says a step ships no code when no wide name can reach the row.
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
- Stack: Go, Bubble Tea, lipgloss
- Components: none change
- Data ownership: no change
- Deployment: no change
- API versioning: not applicable

## Component Paths
- plan/

## Scope
- In: close entry 0000124 with the evidence in `discovery.md`.
- Out: any code change.
- Deferred: none

## Assumptions
- The project name rule `^[A-Za-z0-9._-]+$` stays as it is. Impact if wrong: a wide name could reach the row, and entry 0000124 would apply again.

## Risks
- A later change that widens the name rule reopens the defect. Likelihood low, impact low.

## Dependencies
- Upstream: none
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| none | none | The step ships no requirement. |

## Repo Instructions
None

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 15 Dec 2026 @ 03:21 a.m. GMT
