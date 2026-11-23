---
title: "ADR 0000007: Read only the head and tail of a transcript"
summary: "The reader takes the folder from the records and the title from the first and last 64 KiB of each file."
status: "accepted"
component: "resume"
version: "0.4.0"
---
# ADR-0000007 - Read only the head and tail of a transcript

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Component:** resume
**File:** `docs/adr/0000007-read-transcript-head-and-tail.md`
**Date:** 2026-11-23

## Context

A transcript can reach many megabytes. A list of a busy repo touches hundreds of files. The folder name under `~/.claude/projects/` encodes the path and loses information, so two paths can share one name.

## Decision

The reader reads the first 64 KiB and the last 64 KiB of each file. It parses each complete line as one JSON record. It skips a partial line, a malformed line, and an unknown record type. It takes the folder from the first `cwd` value and the title from the latest `custom-title`, `ai-title`, or `last-prompt` record. It never uses the folder name.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Read the whole file | Finds every record | Cost grows with file size | A large transcript slows every list. |
| Decode the folder name | No file read | The encoding loses characters | Two paths can map to one name. |
| Keep an index file | Fast list | A second store to keep in step | It adds state that Claude Code does not update. |

## Affected Components

| Component | Impact |
|-----------|--------|
| resume | Sets how the reader finds the folder, the id, and the title. |

## Consequences

**Positive:**
- A list costs at most 128 KiB for each file, whatever its size.
- A format change in the middle of a file never breaks the list.

**Negative:**
- A title that Claude Code writes only in the middle of a very large file stays hidden.

**Risks:**
- A first record larger than 64 KiB hides the `cwd`, so the session drops out of the list.

## Related ADRs

- ADR-0000006 - related-to

## Supersedes

- none

## Superseded By

- none
