---
title: "Requirement: REQ-003 - Name resolution"
summary: "A name resolves by exact match, then by unique prefix, and never by guess."
status: "active"
version: "0.2.0"
---
# Requirement: REQ-003 - Name resolution

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000008-repo-catalogue
**Source:** US-003
**Priority:** must-have

## User Story

As a phone user, I give a short repo name, so that `ccl` resolves one repo or refuses and names the candidates.

## Functional Requirements
- `repos.Resolve(list, query)` first checks the query against the name rule and returns `ErrInvalidName` on a mismatch.
- If one or more repos have the name equal to the query, it uses that set and ignores prefix matches. Two repos with the same name and different paths make the set ambiguous.
- Otherwise it uses the repos whose name starts with the query.
- One distinct path in the set resolves. More than one returns an `*AmbiguousError` that lists each candidate. An empty set returns `ErrNotFound`.
- Matching is case-sensitive.
- `ccl repos {name}` prints the resolved repo, or exits 1 and names each candidate. A name outside the rule exits 2.

## Acceptance Criteria
- [ ] AC-1: Exact beats prefix
  - Given repos `app` and `app-web`
  - When the query is `app`
  - Then `Resolve` returns `app`
- [ ] AC-2: Unique prefix resolves
  - Given repos `catalogue` and `launcher`
  - When the query is `cat`
  - Then `Resolve` returns `catalogue`
- [ ] AC-3: Ambiguity fails and names candidates
  - Given repos `app-api` and `app-web`
  - When the operator runs `ccl repos app`
  - Then the exit code is non-zero and stderr names both repos

## Dependencies
- REQ-002 for the repo list.

## Input Validation

- [ ] Input source: the command-line argument or the caller's string
- [ ] Allowed character pattern: `^[A-Za-z0-9._-]+$`, and `ccl` rejects any other name before it matches
- [ ] maximum length: 255 characters, and `ccl` rejects a longer name
- [ ] Failure behaviour: return `ErrInvalidName`, and the command exits 2
- [ ] Logging policy: the error text repeats the rejected name once, quoted
