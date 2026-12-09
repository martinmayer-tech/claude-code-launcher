---
title: "Requirement: REQ-002 - tui trust offer"
summary: "The TUI add prompt offers to open Claude Code in an untrusted folder on a second enter, and waits for the trust flag."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - tui trust offer

**Feature:** 0000112-project-add-offers-the-trust-prompt
**Source:** US-002
**Priority:** must-have

## User Story

As a `ccl` user, I press `enter` a second time in the TUI add prompt. Then `ccl` opens Claude Code in the untrusted folder and waits for the trust flag.

## Functional Requirements

- `tui.ErrNotTrusted` is an exported error. `Backend.AddProject` returns an error that wraps it when Claude Code does not trust the folder.
- On that error, the model keeps the path and the name. It sets a status line that names the folder and offers to open Claude Code there on a second `enter`. The line says that any other key cancels.
- A second `enter` sets the status `Waiting up to 2 minutes for you to accept the trust prompt in {folder}`. It calls `Backend.AddProjectAfterTrust(path, name)` as a background command.
- `cli` implements `AddProjectAfterTrust`. It opens the window, polls every 2 seconds for up to 2 minutes, and saves the project, as the CLI does.
- Any other key cancels the offer and acts as it does today.
- The `tui` component runs no process.
- The step adds no key.

## Acceptance Criteria

- [ ] AC-1: an untrusted add shows the offer
  - Given a fake backend whose `AddProject` returns `ErrNotTrusted`
  - When the human submits a path and a name
  - Then the status line names the folder and the second `enter`, and the backend opened no window
- [ ] AC-2: the second enter waits and adds
  - Given the offer on screen
  - When the human presses `enter`
  - Then the status line says it waits, and the backend receives `AddProjectAfterTrust` with the path and name
- [ ] AC-3: another key cancels
  - Given the offer on screen
  - When the human presses `esc`
  - Then the backend receives no `AddProjectAfterTrust` call

## Input Validation

- [ ] Input source: the path and name from the add prompt
- [ ] Allowed pattern: the values that the prompt accepts today
- [ ] Failure behaviour: show the error in the status line
