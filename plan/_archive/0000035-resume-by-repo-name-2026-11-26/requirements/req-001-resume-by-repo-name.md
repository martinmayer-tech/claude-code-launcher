---
title: "Requirement: REQ-001 - Resume by repo name"
summary: "ccl resume resolves a short repo name through the repo catalogue and keeps the folder path form."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Resume by repo name

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000035-resume-by-repo-name
**Source:** US-001
**Priority:** must-have

## User Story

As a phone user, I run `ccl resume {short name}`, so that I list or resume the sessions of that repo without typing its path.

## Functional Requirements
- `resolveRepo` in `src/cli/resume.go` calls the same function as `ccl open` for the repo argument.
- An argument with a `/`, or a leading `~` or `.`, resolves as a folder path, as today.
- Any other argument resolves through `repos.Resolve` over the catalogue.
- A name that matches no repo exits non-zero and says that no repo matches.
- An ambiguous name exits non-zero and names each candidate.
- An invalid name exits 2 with a usage error.

## Acceptance Criteria
- [ ] AC-1: Resolve a short name
  - Given a fake repo list with one repo named `alpha` and a transcript for it
  - When the user runs `ccl resume alpha`
  - Then the command lists the sessions of that repo
- [ ] AC-2: Reject an ambiguous name
  - Given two repos whose names share the prefix `al`
  - When the user runs `ccl resume al`
  - Then the command exits non-zero and names both candidates
- [ ] AC-3: Reject an unknown name and keep the path form
  - Given no repo named `nope`
  - When the user runs `ccl resume nope`, or runs `ccl resume {folder path}`
  - Then the first exits non-zero with "no repo matches" and the second lists sessions as today

## Dependencies
- `repos.Resolve` and `catalogue()` in the `repos` and `cli` components.
