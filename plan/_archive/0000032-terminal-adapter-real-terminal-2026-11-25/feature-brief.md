---
title: "Feature Brief - Terminal adapter works on real Terminal"
summary: "Makes open, list, and doctor work against real Terminal by fixing the tab separator, the list speed, the launcher cleanup, and the doctor fix text."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Terminal adapter works on real Terminal

**Feature ID:** 0000032-terminal-adapter-real-terminal

## Business Goal

`ccl install` fails on the MacBook with three `FAIL` lines. After this step, `ccl doctor` reports `ok` for `automation-terminal-window` with 9 or more Terminal windows open. `list.applescript` ends within 5 seconds, down from 29 seconds.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Tab separator | As a ccl user, I open a session, so that ccl reads the window id and tty from real Terminal. | must-have | 1 |
| Fast list | As a ccl user with 9 windows open, I list sessions, so that the call ends inside the 15-second timeout. | must-have | 1 |
| Launcher kept | As a ccl user, I run a failed probe, so that Terminal can still start the launcher script. | must-have | 1 |
| Precise doctor fix | As a ccl user, I read a `FAIL` line, so that the fix matches the failure. | must-have | 1 |
| Ignore the binary | As a ccl developer, I build `ccl` in the repo root, so that git ignores the binary. | should-have | 1 |

## Waves

One wave.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| terminal | component-pack | existing | AppleScript adapter, launcher, fake, contract suite |
| install | component-pack | existing | Probes and the doctor fix text |

### Data Ownership

None. Neither component owns data.

### Integration Points

The Go interface of `terminal` stays unchanged.

## Stack

Go, `go test`, GitHub Actions. Build target: local.

## Scope Boundaries

### In Scope
- Join fields with `character id 9` in `open.applescript` and `list.applescript`.
- Read ids and ttys in bulk, then titles in one more call, in `list.applescript`.
- Keep the launcher after a failed parse or a timeout.
- Name the failure in each doctor fix: parse error, timeout, or denied grant.
- Add `/ccl` to `.gitignore`.
- A unit test that feeds the parser the word `tab`.

### Out of Scope
- Changes to the Go `Terminal` interface.
- Other terminal emulators.

### Deferred
- The `CCL_E2E=1` suite runs in P3. If the Automation grant is missing, the human verifies it after the step.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| List latency | Under 5 seconds with 9 windows open | `time osascript src/terminal/scripts/list.applescript` |

## Constraints and Assumptions

### Constraints
- No new Go module.
- No caller text enters AppleScript source.

### Assumptions
- `character id 9` returns a tab inside a `tell application "Terminal"` block.

## Scenario Paths

**Happy path:** `ccl open` runs `open.applescript`, parses `id<TAB>tty`, and returns the window.

> `ccl doctor` reports `ok` for all three automation probes.

**First-run path:** The first call may prompt for the Automation grant.

> The adapter maps error -1743 to `ErrPermission`. Doctor names the grant.

**Error / sad path:** Output with the word `tab`, a timeout, or a denied grant.

> Each failure gets its own fix text. The launcher stays on disk.

**Cross-session continuity:** A launcher left after a failed probe.

> `Close` removes it by the title uuid when the window exists.

## Acceptance Criteria

- [ ] The parser rejects output that holds the word `tab` in place of a tab character.
- [ ] `open.applescript` and `list.applescript` return tab-separated fields from real Terminal.
- [ ] `list.applescript` ends within 5 seconds with 9 windows open.
- [ ] A failed probe never deletes a launcher script that Terminal hasn't started.
- [ ] Each `FAIL` fix text names its failure.
- [ ] `/ccl` is in `.gitignore`.
