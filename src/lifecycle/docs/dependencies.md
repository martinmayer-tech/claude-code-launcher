# Dependencies: lifecycle

## Runtime

None. The component uses the Go standard library only (ADR-0000001).

## Build and CI tools

The component adds no tool.

## Other components

| Component | Use |
|-----------|-----|
| registry | `Entry` and `Status` types, and `Reconcile` through the `Reconciler` interface |
| sessions | `CloseResult` and the `Close` call through the `Closer` interface |
| resume | `Request`, `Session`, `Result`, `ErrSessionOpen`, and the `Resume` call through the `Reopener` interface |
| hub | `Supervisor` calls `TakeLock` and `JobOpen`, and `Agent` uses `Runner`, `Cmd`, and `ErrLocked`. |
| cli | The `ccl snapshot`, `ccl restore`, `ccl update`, `ccl restart`, and `ccl job-run` command files call this component |

## System programs

| Program | Use |
|---------|-----|
| `kill` system call | Signal 0 for the liveness check. Signal `SIGKILL` to a process group for the upgrade timeout. |
| `/bin/launchctl` | `bootstrap` and `bootout` for the job. |
| `brew` | `list --cask` and `upgrade --cask`. The component looks in `/opt/homebrew/bin` and `/usr/local/bin`. |
| `claude` | `--version`, found on `PATH`. |
| `plutil` | Only the test that lints the plist. The test skips when the program is absent. |
