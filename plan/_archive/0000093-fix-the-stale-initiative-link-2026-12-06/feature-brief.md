---
title: "Feature Brief - Fix a stale initiative link"
summary: "Points the registry migration proposal at the archived initiative chart that it cites."
status: "draft"
version: "0.1.0"
---
# Feature Brief - Fix a stale initiative link

**Feature ID:** 0000093-fix-the-stale-initiative-link

## Business Goal

`src/registry/docs/migrations/proposed-waiting-status.md` cites a chart at `plan/current-initiative/`. A reader who follows the path finds a different initiative. The path must name the archived chart.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Fix the path | As a maintainer, I follow the path in the proposal, so that I reach the chart that approved it | could-have | 1 |

## Scope Boundaries

### In Scope
- One path in the registry migration proposal

### Out of Scope
- Code changes

### Deferred
- Nothing deferred

## Acceptance Criteria

- [ ] `grep -rn "plan/current-initiative" src` finds no match.

## Source

Backlog entry 0000088, filed 2026-12-03. The entry says that the 0000076 delivery moved the chart. The link target check in `discovery.md` contradicts it.
