---
title: "Requirement: REQ-004 - Usage errors point to help"
summary: "A usage error prints one message and a pointer to the help page to stderr and exits 2."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Usage errors point to help

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Source:** US-004
**Priority:** should-have

## User Story

As a launcher user, I see a short message and a help pointer after a usage error, so that I find the fix.

## Functional Requirements
- A usage error prints `ccl: {message}` and then `Run 'ccl {command} --help'` to stderr, and exits 2.
- An unknown command prints `Run 'ccl --help'`.
- `ccl help {topic}` with an unknown topic is a usage error.
- With `--json`, the error object gains a `hint` field with the same pointer.

## Acceptance Criteria
- [ ] AC-1: A usage error names its help page
  - Given `ccl open` with no project
  - When the command fails
  - Then stderr holds the message and `Run 'ccl open --help'` and the exit code is 2
- [ ] AC-2: An unknown command and topic
  - Given `ccl nothing` and `ccl help nothing`
  - When each runs
  - Then each prints `Run 'ccl --help'` to stderr and exits 2

## Dependencies
- REQ-001
