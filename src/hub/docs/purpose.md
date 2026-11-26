# Purpose: hub

The `hub` component runs the hub, the one Claude Code session that coordinates the other sessions. The human drives it from the phone. It writes the hub folder, opens or resumes the hub window, and records the entry with the hub flag. It also supervises the hub, and it reopens the hub when it goes missing.

## Responsibilities

- Write `CLAUDE.md`, the `ccl` skill, and `.claude/settings.json` into the hub folder on every start.
- Keep the allow, ask, and deny lists exact (ADR-0000013).
- Open one window that runs `claude --remote-control Launcher`, with `--session-id` for a new hub and `--resume` for an existing one.
- Record an entry named `hub` with the hub flag, and open no second hub while the first runs.
- Read the update status file at start.
- Check the hub on each `ccl hub ensure` run. Reopen a missing hub, within a limit of three starts in ten minutes. After the third start, stop until `ccl hub start` clears the stopped state.
- Take the lifecycle lock for each check, and skip while a job runs or stays open.
- Write `hub-health.json` with the state and the recent start times.
- Write and load the login launch agent that runs `ccl hub ensure` at load and each minute.

## Not responsible for

- Writing the update status file. Step 9 owns it.
- Writing the hub folder at install time. Step 12 owns install.
- Calling the agent install from `ccl install`. Step 12 owns install.
- Keeping the Mac awake. The human's own `caffeinate` does it.
- Writing `sessions.json` except through the registry API.
- Building AppleScript or launcher text.

## Layout

| Path | Holds |
|------|-------|
| `src/hub/files.go` | `Install` and the text of the three hub files |
| `src/hub/start.go` | `Starter`, `Start`, `Running`, and the update status read |
| `src/hub/supervisor.go` | `Supervisor` and `Ensure` |
| `src/hub/health.go` | `hub-health.json` read and write |
| `src/hub/agent.go` | `Agent`, its plist, and the `launchctl` calls |
| `src/hub/files_test.go` | The tests for REQ-001 |
| `src/hub/start_test.go` | The tests for REQ-002, REQ-003, and REQ-004 of the hub session |
| `src/hub/supervisor_test.go` | The tests for the supervisor, REQ-001 to REQ-003 |
| `src/hub/agent_test.go` | The tests for the launch agent, REQ-004 |
