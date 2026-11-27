# Dependencies: cli

## Runtime

None. The component uses the Go standard library only (ADR-0000001).

## Build and CI tools

| Tool | Version | Use |
|------|---------|-----|
| `gofumpt` | v0.12.0 | Format check |
| `golangci-lint` | v2.15.0 | Lint |
| `govulncheck` | v1.10.0 | Vulnerability scan |

## Other components

| Component | Use |
|-----------|-----|
| `repos` | `src/cli/repos.go` calls `Load`, `ConfigPath`, `List`, and `Resolve` for `ccl repos`. `src/cli/open.go` calls `List` and `Resolve` to turn a short name into a folder. |
| `projects` | `src/cli/project.go` calls `CheckTrusted`, `ClaudeJSONPath`, `ValidName`, and the `Store` methods for `ccl project`. |
| `sessions` | `src/cli/open.go` calls `Opener.Open` for `ccl open`. `src/cli/close.go` calls `Closer.Close` and `CloseAll`. `src/cli/list.go` calls `WindowSource`. |
| `registry` | `src/cli/list.go` calls `Reconcile`. |
| `lifecycle` | `src/cli/snapshot.go` calls `Job.Snapshot`, and `src/cli/restore.go` calls `Job.Restore`. `src/cli/update.go` calls `Launcher.Start`, `Updater.Run`, and `Bootout`. |
| `resume` (also) | `src/cli/snapshot.go` builds the real `Resumer` for the job. |
| `terminal` | `src/cli/list.go` and `src/cli/close.go` build the real `AppleScript` adapter. |
| `hub` | `src/cli/hub.go` calls `Starter.Start` for `ccl hub start`, `Supervisor.Ensure` for `ccl hub ensure`, and `Agent.Install` and `Agent.Remove` for `ccl hub agent`. It also passes `resume.NewProcesses` as the process list. |
| `resume` | `src/cli/hub.go` calls `NewProcesses`. |
| `install` | `src/cli/install.go` calls `Installer`, the three probes, and `RunTerminalProbe`. `src/cli/doctor_checks.go` calls `BinaryPath` and the probes. |
