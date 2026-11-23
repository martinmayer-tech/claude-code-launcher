---
title: "Requirement: REQ-002 - Session list"
summary: "The lister finds the past sessions of one repo under the projects folder and sorts them by last activity."
status: "active"
version: "0.4.0"
---
# Requirement: REQ-002 - Session list

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Source:** US-002
**Priority:** must-have

## User Story

As an operator, I run `ccl resume {repo}`, so that I see the past sessions of that repo.

## Functional Requirements
- `ListSessions(root, repo)` reads every `*.jsonl` file directly inside each folder of `root` and keeps the sessions whose `cwd` equals the repo folder.
- The match follows symbolic links on both sides.
- The lister skips a `-p` session, an empty transcript, and a file with no `cwd`.
- The lister sorts the sessions by file modification time, newest first.
- A missing `root` gives an empty list and no error.
- `ccl resume {repo}` prints one line for each session with the id, the last activity time, and the title. With `--json` it prints one object with a `sessions` array.
- An empty list prints a message that names the repo, and the command exits 0.

## Input Validation

- [x] Input source: the repo argument of the command
- [x] Allowed character pattern: a folder path that exists. `~` expands to the home folder.
- [x] maximum length: the operating system path limit
- [x] Failure behaviour: a missing folder returns a usage error and exit 2
- [x] Logging policy: the command prints titles and ids and never prints a transcript record

## Acceptance Criteria
- [ ] AC-1: Match by record folder
  - Given two project folders whose names mislead and one transcript whose `cwd` is the repo
  - When the lister runs for the repo
  - Then it returns only that transcript
- [ ] AC-2: Skip rules
  - Given a `-p` transcript, an empty file, and a transcript with no `cwd`
  - When the lister runs
  - Then it returns none of them
- [ ] AC-3: Order and empty case
  - Given two matching transcripts with different times, and a second repo with none
  - When the lister runs for each repo
  - Then the first repo lists the newer session first and the second prints a message and exits 0

## Dependencies
- REQ-001
