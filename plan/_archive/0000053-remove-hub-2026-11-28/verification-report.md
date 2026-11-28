# Verification report - 0000053 remove the hub

The agent built `ccl` from the branch and ran it against a temporary `HOME` that held an old hub install. The folder held `hub/CLAUDE.md`, `hub-health.json`, `logs/hub-supervisor.log`, the supervisor plist, and a `sessions.json` entry with `"hub": true`.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1 | `ccl install --no-probe` | verified | Exit 0. No path with `hub` in its name remained under the temporary home. |
| REQ-001 AC-2 | Second `ccl install --no-probe` | verified | Exit 0 with nothing left to remove. |
| REQ-001 AC-3 | Unit test `TestReq001InstallReportsARemovalFailure` | verified | The install returns the removal error. A read-only folder forces it. |
| REQ-001 uninstall | `ccl uninstall` | verified | Exit 0. It removed the binary and the data folder. |
| REQ-002 AC-1 | `ccl hub start` | verified | Exit 2 with `unknown command "hub"`. |
| REQ-002 AC-2 | `TestReq002NoGoFileImportsAHubPackage` | verified | No Go file imports `src/hub`, and `src/hub` is gone. |
| REQ-003 AC-1 | `ccl list --json` on the old `sessions.json` | verified | The entry loads. The row holds no `hub` key. The registry test checks the saved file. |
| REQ-003 AC-2, AC-3 | `TestReq003CloseAllJSON`, `TestReq002SnapshotJSON` | verified | Every running session closes or snapshots. |
| REQ-004 AC-1 | `ccl doctor --json` | verified | No check name holds `hub`. |
| REQ-004 AC-2 | `TestReq003InstallCheck` | verified | The check passes with the binary and no plist. |

`ccl install` also runs `launchctl bootout` for the old job name against the real launchd of the agent's user. The user had no such job.
