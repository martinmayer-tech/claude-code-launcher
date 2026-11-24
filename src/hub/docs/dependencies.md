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
| resume | `src/cli/hub.go` passes `resume.NewProcesses` as the `Processes` value. The `hub` package imports no `resume` code. |
| cli | The `ccl hub start` command file calls this component |

## Files

| File | Owner | Use |
|------|-------|-----|
| `update-status.json` in the ccl folder | Step 9 | `hub` reads it and never writes it. |
