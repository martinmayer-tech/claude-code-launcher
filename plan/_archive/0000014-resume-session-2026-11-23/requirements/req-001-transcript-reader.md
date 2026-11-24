---
title: "Requirement: REQ-001 - Transcript reader"
summary: "The reader takes the folder, session id, entrypoint, and title from the head and tail of one transcript."
status: "active"
version: "0.4.0"
---
# Requirement: REQ-001 - Transcript reader

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Source:** US-001
**Priority:** must-have

## User Story

As an operator, I read a session title and folder from a transcript, so that a list shows the right sessions.

## Functional Requirements
- `ReadTranscript(path)` reads at most 64 KiB from the head and 64 KiB from the tail of the file.
- The reader parses each complete line as one JSON record and ignores a partial line.
- The reader ignores a malformed line and a record of an unknown type, and it keeps the rest.
- The session folder comes from the first `cwd` value in a record, never from the folder name of the transcript.
- The session id is the file name without `.jsonl`. If that name is not a valid id, it comes from the first `sessionId` value.
- The title comes from the latest `custom-title` record, then the latest `ai-title` record, then the latest `last-prompt` record. A prompt title holds at most 80 characters on one line.
- The reader reports `sdk-cli` entrypoints as non-interactive.
- The reader never panics, whatever the bytes of the file.

## Input Validation

- [x] Input source: a transcript file that Claude Code wrote
- [x] Allowed character pattern: any bytes. Only complete JSON lines count.
- [x] maximum length: 64 KiB read from each end
- [x] Failure behaviour: an unreadable file returns an error. Bad content returns what the reader found.
- [x] Logging policy: the reader logs nothing and never returns record text beyond the title

## Acceptance Criteria
- [ ] AC-1: Normal transcript
  - Given a transcript with a `cwd`, a `sessionId`, a `custom-title`, and a `last-prompt`
  - When the reader reads it
  - Then it returns that folder and id, and the title is the custom title
- [ ] AC-2: Hostile transcripts
  - Given an empty file, a truncated last line, an unknown record type, and a line of random bytes
  - When the reader reads each one
  - Then it never panics and it returns the fields it found
- [ ] AC-3: Large transcript
  - Given a 5 MiB transcript
  - When the reader reads it
  - Then it reads at most 128 KiB and still finds a title in the tail

## Dependencies
- none
