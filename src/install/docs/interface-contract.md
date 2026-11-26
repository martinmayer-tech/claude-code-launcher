# Interface contract: install

The package path is `github.com/martinmayer-tech/claude-code-launcher/src/install`. The commands live in `src/cli/install.go`.

## Command line

| Call | Result |
|------|--------|
| `ccl install` | Places and signs the binary, writes the hub folder, loads the agent, and runs the three probes. |
| `ccl install --no-probe` | Skips the probes. |
| `ccl install --json` | Prints `{"binary","identity","hubDir","agent","probes":[{"name","status","detail","fix"}]}`. |
| `ccl uninstall` | Removes the agent, the binary, the data folder, and the empty folders. |
| `ccl uninstall --keep-data` | Leaves the data folder. |
| `ccl uninstall --json` | Prints `{"removed":[...]}`. |
| `ccl probe terminal --out {file}` | Hidden. Lists the Terminal windows and writes `{"status","detail","fix"}` to the file. The fix names the failure: a denied grant, a timeout, or unreadable output. |

| Exit code | Cause |
|-----------|-------|
| 0 | Success. A failed probe still exits 0. |
| 1 | An open job, a failed `codesign`, a failed hub write, or a failed `launchctl bootstrap`. |
| 2 | An unknown argument, a `CCL_SIGN_ID` that fails the pattern, or an `--out` outside the probe folder. |

## Go API

| Name | Use |
|------|-----|
| `Installer{Home, DataDir, Exe, SignID, Runner, Agent, JobOpen, HubInstall}` | The install logic. `HubInstall` defaults to `hub.Install`. |
| `Installer.Install(ctx)` | Returns a `Result{Binary, Identity, HubDir, Agent}`. |
| `Installer.Uninstall(ctx, keepData)` | Returns an `UninstallResult{Removed}`. |
| `AgentManager` | `Install`, `Remove`, and `PlistPath`. `*hub.Agent` fits it. |
| `BinaryPath(home)` | The fixed path of the binary. |
| `Prober` | `Name` and `Probe`. |
| `TerminalWindowProbe`, `HubBashProbe`, `LaunchdProbe` | The three probes. Each embeds an `Env`. |
| `Env{DataDir, Exe, Timeout, Interval, Sleep, NewID}` | What every probe shares. The timeout defaults to 30 seconds. |
| `ProbeResult`, `WriteResult`, `ReadResult` | The probe file. |
| `RunTerminalProbe(ctx, lister, out)` | The body of `ccl probe terminal`. |
| `CheckOut(dataDir, out)` | Accepts only a `.json` file directly inside the probe folder. |
| `ProbeDir(dataDir)` | The probe folder. |

## Errors

`ErrJobOpen` and `ErrBadIdentity`. Test each with `errors.Is`.
