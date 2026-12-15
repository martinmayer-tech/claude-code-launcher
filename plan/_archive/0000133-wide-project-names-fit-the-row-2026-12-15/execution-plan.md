# Execution Plan - Wide project names fit the row

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000133-wide-project-names-fit-the-row
**Version:** 0.36.1
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | none |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-close-entry-0000124.md](requirements/req-001-close-entry-0000124.md) | Close entry 0000124 with evidence and ship no code. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Maintainability | No file under `src/` changes. | 0 changed files | `git diff --stat origin/initiative/0000129-ccl-sessions-stay-accurate -- src` |

## API Summary

None. The step adds no endpoint.

## Data Model Summary

None. The step changes no data.

## Component Interactions

None. No component changes.

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000124 | none found | U-001 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| plan/backlog/0000124-wide-project-names-overfill-the-row/entry.md | 3f62c09 | U-001 |
| plan/backlog/index.md | bd07d18 | U-001 |
| docs/user-guide.md | bd07d18 | U-002 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-001 | none | plan/backlog/ | 1 | The step has one backlog change. | none |
| U-002 | U-001 | docs/ | 2 | It records the result after U-001. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Every project name reaches the TUI through `Store.List`. | A name that bypasses the store could still overfill the row. |

## Open Questions

None.
