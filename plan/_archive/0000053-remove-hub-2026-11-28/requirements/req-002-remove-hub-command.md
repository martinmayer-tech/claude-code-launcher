---
title: "Requirement: REQ-002 - Remove the hub component and command"
summary: "The hub package, the ccl hub command, and their tests and docs are gone."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Remove the hub component and command

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I no longer see a hub command or hub session, so that no empty window opens.

## Functional Requirements
- `src/hub/` and `src/cli/hub.go` with their tests and docs no longer exist.
- `ccl hub` is an unknown command.
- `product.yml`, the component registry, and the dependency graph no longer name `hub`.
- The install help text no longer names the hub.

## Acceptance Criteria
- [ ] AC-1: The command is gone
  - Given the built `ccl`
  - When the human runs `ccl hub start`
  - Then the command exits non-zero as an unknown command
- [ ] AC-2: No hub package
  - Given the repo
  - When a test scans `src/` and the living docs
  - Then no Go file imports a `hub` package and `product.yml` lists no `hub` component

## Dependencies
- REQ-001 (install stops importing `hub`)
