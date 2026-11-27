# Purpose: resume

The `resume` component reads Claude Code transcripts, lists the past sessions of a repo, and reopens one in a Terminal window. It turns Remote Control on only when the request asks.

## Responsibilities

- Read the folder, session id, entrypoint, and title from the head and tail of a transcript.
- List the past sessions of a repo, newest first, and skip `-p` runs.
- Pick a session by id or by a unique prefix.
- Refuse a session that still runs.
- Open a window that runs `claude --resume`, and fail an early exit.
- When `Request.RemoteControl` is true, add `--remote-control` and retry once with `--settings` after an early exit.

## Not responsible for

- Repo aliases and roots. The `repos` component owns them, and `src/cli/resume.go` resolves a short name through it.
- Opening a new session, and listing or closing live sessions. Steps 5 and 6 add those commands.
- Any change to a transcript.
- Any third-party Go module.

## Layout

| Path | Holds |
|------|-------|
| `src/resume/transcript.go` | The transcript reader |
| `src/resume/list.go` | The session list and the default projects folder |
| `src/resume/resume.go` | Session lookup, the open check, and the resume logic |
| `src/resume/process.go` | The process list and the claude command-line match |
| `src/cli/resume.go` | The `ccl resume` command |
