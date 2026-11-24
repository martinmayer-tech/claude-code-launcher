# Purpose: install

The `install` component places the `ccl` binary at a fixed path, signs it, and sets up the hub folder and the hub supervisor agent. It removes them again on request. It also probes the Terminal Automation grant from three contexts.

## Responsibilities

- Copy the running binary to `~/.local/bin/ccl` through a temp file and a rename, with mode `0755`.
- Sign the copy with `/usr/bin/codesign`, ad hoc or with the identity in `CCL_SIGN_ID` (ADR-0000016).
- Check the identity against a fixed pattern before any write.
- Write the hub folder and the supervisor agent through the `hub` API.
- Remove the agent, the binary, the data folder, and the empty folders that install made.
- Refuse install and uninstall while an update or restart job is open.
- Probe the Automation grant from a Terminal window, the hub's Bash tool, and a launchd job (ADR-0000017).

## Not responsible for

- The doctor checks for Claude Code, auth, sleep, and window restore. The `cli` component owns them (ADR-0000018).
- Homebrew packaging and notarisation.
- Keeping the Mac awake.
- Writing `sessions.json`, `job.json`, `update.json`, or `hub-health.json`.

## Layout

| Path | Holds |
|------|-------|
| `src/install/install.go` | `Installer`, `Install`, the identity check, and the binary copy |
| `src/install/uninstall.go` | `Uninstall` and the removal of empty folders |
| `src/install/probe.go` | The result file, `RunTerminalProbe`, `CheckOut`, and the shared wait |
| `src/install/contexts.go` | The three probes and the probe plist |
| `src/install/install_test.go` | The tests for REQ-001 |
| `src/install/uninstall_test.go` | The tests for REQ-002 |
| `src/install/probe_test.go` | The tests for REQ-004 |
