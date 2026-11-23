---
title: "Requirement: REQ-004 - Quality gates"
summary: "One macOS CI job runs every gate."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Quality gates

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Source:** US-004
**Priority:** must-have

## User Story

As a maintainer, I rely on one macOS CI job, so that every unattended step passes the same gates.

## Functional Requirements
- The job runs on `macos-latest` for each pull request and push to `main` and `initiative/**`.
- `setup-go` reads the Go version from `go.mod`.
- The job runs these gates in order: `gofumpt`, `golangci-lint`, `govulncheck`, `go test -race`, the coverage gate, `plutil -lint`, and `osacompile`.
- The coverage gate fails below 80% of statements.
- The `plutil` and `osacompile` gates pass when the repo holds no matching file.
- `go.mod` holds no `require` line.

## Acceptance Criteria
- [ ] AC-1: Coverage gate fails low coverage
  - Given a coverage profile with 79% of statements
  - When the coverage gate runs
  - Then it exits 1 and names the figure
- [ ] AC-2: Coverage gate passes
  - Given a coverage profile with 80% of statements
  - When the coverage gate runs
  - Then it exits 0
- [ ] AC-3: File gates
  - Given a `.plist` file with a syntax error
  - When the file gate runs
  - Then it exits 1 and names the file

## Dependencies
- REQ-001
