# Dependencies: hub

## Runtime

None. The component uses the Go standard library only (ADR-0000001). At run time the launcher calls `claude`.

## Build and CI tools

The component adds no tool.

## Other components

| Component | Use |
|-----------|-----|
| terminal | `Terminal.Open`, `Terminal.Close`, and `NewUUID` |
| registry | `List`, `Add`, and `Update` on `sessions.json` |
| lifecycle | `TakeLock` and `JobOpen` for the supervisor, and `Runner`, `Cmd`, and `ErrLocked`. `lifecycle` never imports `hub`. |
| resume | `src/cli/hub.go` passes `resume.NewProcesses` as the `Processes` value. The `hub` package imports no `resume` code. |
| cli | The `ccl hub start` command file calls this component |

## Files

| File | Owner | Use |
|------|-------|-----|
| `update.json` in the ccl folder | lifecycle | `hub` reads it and never writes it. `cli` passes the path from `lifecycle.StatusPath`. |
| `hub-health.json` in the ccl folder | hub | The supervisor reads and writes it. |
| `com.ccl.hub-supervisor.plist` in `~/Library/LaunchAgents` | hub | `Agent` writes and deletes it. |
| `job.lock` and `job.json` in the ccl folder | lifecycle | `hub` takes the lock and reads the phase through `TakeLock` and `JobOpen`. |
