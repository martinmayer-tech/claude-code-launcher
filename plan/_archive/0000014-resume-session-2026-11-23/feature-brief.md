---
title: "Feature Brief - Resume a past session"
summary: "A resume component and a ccl resume command that list past Claude Code sessions of a repo and reopen one with Remote Control on."
status: "approved"
version: "0.4.0"
---
# Feature Brief - Resume a past session

**Feature ID:** 0000014-resume-session

## Business Goal

The human wants to reopen a past conversation with Remote Control on, as `/resume` does. `ccl resume {repo}` lists the past sessions of a repo. `ccl resume {repo} {id}` reopens one in a visible Terminal window.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Transcript reader | As an operator, I read a session title and folder from a transcript, so that a list shows the right sessions. | must-have | 1 |
| Session list | As an operator, I run `ccl resume {repo}`, so that I see the past sessions of that repo. | must-have | 1 |
| Resume command | As an operator, I run `ccl resume {repo} {id}`, so that the session reopens with Remote Control on. | must-have | 1 |
| Open-session refusal | As an operator, I get an error when the session is still open, so that I never run it twice. | must-have | 1 |
| Failed-resume handling | As an operator, I see a failure when the session exits within 10 seconds, so that a dead window never counts as a success. | must-have | 1 |

## Waves

One wave. The five features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| resume | component-pack | new | Read transcripts, list past sessions, and resume one through the Terminal interface. |
| cli | component-pack | existing | Register the `resume` command and wire the real dependencies. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `~/.claude/projects/` transcripts | Claude Code (external) | `resume` reads only |
| `sessions.json` | registry | `resume` writes through the registry API |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| resume | terminal | `Terminal.Open` and `Terminal.Close` | `src/terminal/docs/interface-contract.md` |
| resume | registry | `Add`, `Update`, and `List` | `src/registry/docs/interface-contract.md` |
| resume | claude | `claude --resume {id} --name {n} --remote-control {n}` inside the launcher | `src/resume/docs/interface-contract.md` |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go, with the standard library only |
| Runtime | Go binary on macOS |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | `testing` from the standard library |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions on `macos-latest` |
| Build target | local |

## Scope Boundaries

### In Scope
- A transcript reader that reads the head and the tail of each file.
- `ccl resume {repo}` to list and `ccl resume {repo} {id}` to reopen, with `--name` and `--json`.
- The title order `custom-title`, `ai-title`, `last-prompt`, and a skip of unknown records and `-p` sessions.
- A refusal to resume an open session.
- The `--settings '{"remoteControlAtStartup":true}'` fallback and the 10 second failure rule.

### Out of Scope
- Repo aliases and roots. Step 4 adds the catalogue, and `{repo}` is a folder path until then.
- `ccl open`, `ccl list`, and `ccl close`. Steps 5 and 6 add them.
- Editing or deleting transcripts.

### Deferred
- A real `claude --resume` run needs a claude.ai login and an Automation grant. The human verifies it.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Read size | At most 128 KiB per transcript, whatever its size | A test with a 5 MiB fixture counts bytes read |
| Robustness | The parser never panics on any input | A fuzz-style table of malformed lines |

## Constraints and Assumptions

### Constraints
- No unit test calls `osascript` or `claude`.
- The cwd comes from the transcript records, never from the folder name.

### Assumptions
- Conversation records carry `cwd` and `sessionId`. A `-p` run has `entrypoint` `sdk-cli`.
- `claude --resume {id}` finds the session from the folder it starts in.

## Scenario Paths

**Happy path:**

> The operator runs `ccl resume api`. The command lists sessions with id, title, and last activity. The operator runs `ccl resume api {id}`. A Terminal window opens and runs `claude --resume {id} --name api --remote-control api`. The registry records the session.

**First-run path:**

> No `~/.claude/projects/` folder exists, or no transcript matches the repo. The list is empty and the command exits 0 with a message. A resume of an unknown id fails and names the repo.

**Error / sad path:**

> A truncated, empty, or unknown-type transcript never stops the list. A prefix that matches two sessions fails and names both. An open session fails with exit 1. A session that exits within 10 seconds triggers the `--settings` retry once. A second early exit fails the command.

**Cross-session continuity:**

> The command keeps no state of its own. The registry entry it writes survives the command. A second `ccl resume` of the same session finds the first window by its tty and refuses.

## Acceptance Criteria

- [ ] Fixture tests cover normal, empty, truncated, unknown-type, and large transcripts, and the parser never panics.
- [ ] The title comes from `custom-title`, then `ai-title`, then `last-prompt`. The reader skips `-p` sessions.
- [ ] The reader reads only the head and the tail of each file.
- [ ] Resuming an open session exits non-zero.
- [ ] The launcher argv is `claude --resume {id} --name {n} --remote-control {n}`. The fallback adds `--settings '{"remoteControlAtStartup":true}'`.
- [ ] An exit within 10 seconds counts as a failed resume.
- [ ] Statement coverage is 80% or more, and `go.mod` holds no third-party module.
