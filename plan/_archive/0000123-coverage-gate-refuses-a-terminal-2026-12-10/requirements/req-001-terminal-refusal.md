---
title: "Requirement: REQ-001 - Terminal refusal"
summary: "The coverage gate exits at once when standard input is a terminal."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Terminal refusal

**Feature:** 0000123-coverage-gate-refuses-a-terminal
**Source:** US-001
**Priority:** must-have

## User Story

As a developer, I run the gate with no pipe, so that I see the full command at once.

## Functional Requirements
- If standard input is a terminal, `scripts/coverage-gate.sh` writes a usage line to standard error and exits 2.
- The usage line names the full piped command.
- A piped call keeps its current output and exit codes.

## Acceptance Criteria
- [ ] AC-1: terminal call
  - Given standard input on a terminal
  - When the developer runs the script
  - Then it prints the usage line and exits 2 within a second
- [ ] AC-2: piped call
  - Given a coverage report on standard input
  - When the script runs
  - Then it passes or fails on the threshold as before

## Dependencies
- none
