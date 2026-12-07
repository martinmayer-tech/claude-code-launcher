# Purpose: install

The `install` component places the `ccl` binary at a fixed path and signs it. It removes the files and launch job of an old hub install. It also probes the Terminal Automation grant from two contexts.

## Responsibilities

- Copy the running binary to `~/.local/bin/ccl` through a temp file and a rename, with mode `0755`.
- Sign the copy with `/usr/bin/codesign`, ad hoc or with the identity in `CCL_SIGN_ID` (ADR-0000016).
- Check the identity against a fixed pattern before any write.
- Boot out the old hub supervisor job and delete its plist, hub folder, health file, and log (ADR-0000031).
- Drop the old hub session entry through the registry API (ADR-0000039).
- Remove the binary, the data folder, and the empty folders that install made.
- Refuse install and uninstall while an update or restart job is open.
- Probe the Automation grant from a Terminal window and a launchd job (ADR-0000017, amended by ADR-0000031).

## Not responsible for

- The doctor checks for Claude Code, auth, sleep, and window restore. The `cli` component owns them (ADR-0000018).
- Homebrew packaging and notarisation.
- Keeping the Mac awake.
- Writing `sessions.json` (the registry does that), `job.json`, or `update.json`.

## Layout

| Path | Holds |
|------|-------|
| `src/install/install.go` | `Installer`, `Install`, the identity check, and the binary copy |
| `src/install/legacy.go` | `LegacyPlist` and the cleanup of an old hub install |
| `src/install/uninstall.go` | `Uninstall` and the removal of empty folders |
| `src/install/probe.go` | The result file, `RunTerminalProbe`, `CheckOut`, and the shared wait |
| `src/install/contexts.go` | The two probes and the probe plist |
| `src/install/install_test.go` | The tests for REQ-001 |
| `src/install/uninstall_test.go` | The tests for REQ-002 |
| `src/install/probe_test.go` | The tests for REQ-004 |
