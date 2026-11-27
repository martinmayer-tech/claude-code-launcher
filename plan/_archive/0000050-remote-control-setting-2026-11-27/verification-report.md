# Verification report - 0000050-remote-control-setting

The agent built `ccl` with `go build` and ran it against a temporary `HOME` with one seeded project folder. `ccl open` and `ccl resume` open a real Terminal window, so the agent did not run them against the real Terminal.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1: the default is off | CLI run of `ccl project list` over a project with no `remote-control` file | verified | The row ended `remote-control off`. |
| REQ-001 AC-2: only `on` turns it on | Fake files in tests | verified (tests) | `TestReq001OnlyOnTurnsItOn` |
| REQ-001 AC-3: a set survives a new process | CLI run of `ccl project set` then `ccl project list --json` in new processes | verified | The JSON row held `"remoteControl":true`. |
| REQ-002 AC-1: set on writes the file | CLI run | verified | Exit 0. The file held `on`, then `off` after the second call. The folder held only `path` and `remote-control`. |
| REQ-002 AC-2: a bad value fails | CLI run with `maybe` | verified | Exit 2 and the usage line. |
| REQ-002 AC-3: an unknown project fails | CLI run with `ghost` | verified | Exit 1. The error named `ghost` and `ccl project list`. |
| REQ-003 AC-1: open is off by default | Fake terminal in tests | verified (tests) | `TestReq003OpenWithNoSettingFileOmitsTheFlag`, `TestReq003OffPassesNoRemoteControl` |
| REQ-003 AC-2: on passes the flag | Fake terminal in tests | verified (tests) | `TestReq003OpenWithSettingOnPassesTheFlag`, `TestReq003SettingChangeAppliesToTheNextOpen` |
| REQ-003 AC-3: resume follows the current setting | Fake terminal in tests | verified (tests) | `TestReq003ResumeFollowsTheCurrentSetting`, `TestReq003RestoreFollowsTheProjectSetting` |
| REQ-003: a real window starts with the flag | Would open a Terminal window | not-verifiable | The run avoids a real window. The fake terminal covers the launch arguments. |
| REQ-004 AC-1: the session list shows the flag | Fake registry in tests, and a CLI run of `ccl list` with an empty registry | verified (tests) | `TestReq004ListShowsTheFlag`. The CLI run printed `no sessions`. |
| REQ-004 AC-2: the project list shows the setting | CLI run of `ccl project list --json` | verified | The row held `"remoteControl":true` after the set. |
