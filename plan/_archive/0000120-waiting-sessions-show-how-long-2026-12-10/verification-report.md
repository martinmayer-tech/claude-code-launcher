# Verification report - 0000120-waiting-sessions-show-how-long

The agent built `ccl` and ran it with a temporary home folder. That folder held one trusted project and two external session files with live process ids. One file started its wait 3.5 hours earlier. The other held no `statusUpdatedAt`.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| 12 minutes reads `waiting 12m` in the TUI row and `ccl list` | Tests with a fixed clock: `src/tui/wait_test.go`, `src/cli/wait_test.go` | not-verifiable by execution | A `ccl` entry needs a real Terminal window. The tests pass. |
| An external file 3 hours old reads `waiting 3h` | `ccl list` and the TUI in a pseudo-terminal | verified | Both showed `waiting 3h` |
| `<1m`, minutes, hours, days, rounded down | `src/tui/wait_test.go` | verified for hours by execution, the other units by test | 3.5 hours read `3h` |
| `--json` adds `waitingSince` on waiting sessions only | `ccl list --json` | verified for presence and RFC 3339 form | The row with a start held it, and the row with no start did not. A running row is a test case. |
