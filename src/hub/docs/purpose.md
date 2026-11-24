# Purpose: hub

The `hub` component runs the hub, the one Claude Code session that coordinates the other sessions. The human drives it from the phone. It writes the hub folder, opens or resumes the hub window, and records the entry with the hub flag.

## Responsibilities

- Write `CLAUDE.md`, the `ccl` skill, and `.claude/settings.json` into the hub folder on every start.
- Keep the allow, ask, and deny lists exact (ADR-0000012).
- Open one window that runs `claude --remote-control Launcher`, with `--session-id` for a new hub and `--resume` for an existing one.
- Record an entry named `hub` with the hub flag, and open no second hub while the first runs.
- Read the update status file at start.

## Not responsible for

- Restarting a failed hub. Step 11 owns the supervisor.
- Writing the update status file. Step 9 owns it.
- Writing the hub folder at install time. Step 12 owns install.
- Writing `sessions.json` except through the registry API.
- Building AppleScript or launcher text.

## Layout

| Path | Holds |
|------|-------|
| `src/hub/files.go` | `Install` and the text of the three hub files |
| `src/hub/start.go` | `Starter`, `Start`, and the update status read |
| `src/hub/files_test.go` | The tests for REQ-001 |
| `src/hub/start_test.go` | The tests for REQ-002, REQ-003, and REQ-004 |
