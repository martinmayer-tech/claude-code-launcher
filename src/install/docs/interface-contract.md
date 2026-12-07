# Interface contract: install

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/install`. The commands live in `src/cli/install.go`.

## Command line

| Call | Result |
|------|--------|
| `ccl install` | Places and signs the binary, removes files from an old hub install, and runs the two probes. |
| `ccl install --no-probe` | Skips the probes. |
| `ccl install --json` | Prints `{"binary","identity","probes":[{"name","status","detail","fix"}]}`. A `dev` binary adds a `warning` field. |
| `ccl uninstall` | Removes the old hub job and files, the binary, the data folder, and the empty folders. |
| `ccl uninstall --keep-data` | Leaves the data folder. |
| `ccl uninstall --json` | Prints `{"removed":[...]}`. |
| `ccl probe terminal --out {file}` | Hidden. Lists the Terminal windows and writes `{"status","detail","fix"}` to the file. The fix names the failure: a denied grant, a timeout, or unreadable output. |

| Exit code | Cause |
|-----------|-------|
| 0 | Success. A failed probe still exits 0. |
| 1 | An open job, a failed `codesign`, a failed `launchctl bootstrap`, or a delete of an old hub path that fails for a reason other than a missing path. |
| 2 | An unknown argument, a `CCL_SIGN_ID` that fails the pattern, or an `--out` outside the probe folder. |

## Go API

| Name | Use |
|------|-----|
| `Installer{Home, DataDir, Exe, SignID, Runner, UID, JobOpen, Registry}` | The install logic. `UID` names the launchd domain `gui/{uid}` for the legacy bootout. `Registry` is optional. |
| `Installer.Install(ctx)` | Boots out and deletes the old hub job and files, drops the hub entry through `Registry`, then returns a `Result{Binary, Identity}`. |
| `Installer.Uninstall(ctx, keepData)` | Returns an `UninstallResult{Removed}`. |
| `LegacyPlist(home)` | The path of `com.ccl.hub-supervisor.plist` in `~/Library/LaunchAgents`. |
| `BinaryPath(home)` | The fixed path of the binary. |
| `Prober` | `Name` and `Probe`. |
| `TerminalWindowProbe`, `LaunchdProbe` | The two probes. Each embeds an `Env`. |
| `Env{DataDir, Exe, Timeout, Interval, Sleep, NewID}` | What every probe shares. The timeout defaults to 30 seconds. |
| `ProbeResult`, `WriteResult`, `ReadResult` | The probe file. |
| `RunTerminalProbe(ctx, lister, out)` | The body of `ccl probe terminal`. |
| `CheckOut(dataDir, out)` | Accepts only a `.json` file directly inside the probe folder. |
| `ProbeDir(dataDir)` | The probe folder. |

## Legacy cleanup

`Install` and `Uninstall` run `launchctl bootout gui/{uid}/com.ccl.hub-supervisor` and ignore a failure. They then delete these paths. A missing path is no error. Any other error fails the command.

- `~/Library/LaunchAgents/com.ccl.hub-supervisor.plist`
- `{data}/hub`
- `{data}/hub-health.json`
- `{data}/logs/hub-supervisor.log`

When `Installer.Registry` has a handle, `Install` then calls `RemoveByRepoPath` for `{data}/hub`. It removes the `hub` session entry and no other. `Uninstall` does not, because it deletes the data folder.

## Errors

`ErrJobOpen` and `ErrBadIdentity`. Test each with `errors.Is`.
