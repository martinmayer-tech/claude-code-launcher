# Verification report: 0000091-install-stamps-the-version

The run verified all three acceptance criteria by execution. It used a clean clone and a temporary `HOME`.

| Criterion | What ran | Outcome | Observation |
|-----------|----------|---------|-------------|
| A `dev` binary warns and still installs | A plain `go build`, then `install --no-probe`, with and without `--json` | verified | Exit 0. The text output holds a `warn` line that names `scripts/install.sh`. The JSON output holds a `warning` field. |
| A stamped binary does not warn | `scripts/install.sh --no-probe` | verified | Exit 0. The output holds the `Installed ccl` line and no warning. |
| The script installs a binary that prints the newest tag | `scripts/install.sh --no-probe` run from `/tmp`, then the installed `ccl --version` | verified | The newest tag is `v0.25.0`, and the binary printed `ccl 0.25.0`. |

The run passed `--no-probe`, so it did not run the two Automation probes. This step does not change them. Before the run, `launchctl print` found no legacy hub job for the install to remove.

## Requirement coverage

| Requirement | Criterion | Test |
|-------------|-----------|------|
| REQ-001 | AC-1 | `TestReq001InstallScriptStampsTheNewestTag` |
| REQ-001 | AC-2, AC-3 | `TestReq001InstallScriptRefusesABadRepo` |
| REQ-002 | AC-1 | `TestReq002InstallWarnsOnADevBinary`, `TestReq002InstallWarnsInJSON` |
| REQ-002 | AC-2 | `TestReq002InstallDoesNotWarnOnAStampedBinary` |
