# Verification report - 0000052-session-tui

The agent built `ccl` with `go build` and ran it in a pseudo terminal with a temporary `HOME` that held one seeded project. A pseudo terminal sends keys to the real program. The run did not press `o`, `r` with a session, `s`, or `R` against Terminal.app, because those keys open and close real windows. The fake backend covers those calls.

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| AC-1: a model test sees the matching open and close calls | Go tests with a fake backend | verified (tests) | `TestReq002OpenCallsTheBackend`, `TestReq003CloseNeedsTwoPresses` |
| AC-2: `ccl` with no arguments opens the TUI | CLI run in a pseudo terminal | verified | The screen drew the Projects and Sessions boxes and the key footer. |
| AC-2: `ccl --help` still prints help | CLI run | verified | Exit 0 and the usage text. |
| AC-2: `ccl` in a pipe prints help | CLI run with `head` | verified | The usage text, no screen. |
| AC-2: `ccl --json` prints help | CLI run | verified | `{"commands":[...]}`. |
| AC-2: `ccl tui` in a pipe fails | CLI run with `cat` | verified | Exit 1 and the message `ccl tui needs a terminal for input and output`. |
| AC-2: `ccl tui --json` fails | CLI run | verified | Exit 2 and `{"error":"usage: ccl tui"}`. |
| REQ-001: the lists show the project and its setting | CLI run in a pseudo terminal over a seeded project | verified | The row read `demo  /tmp/demo-repo  remote-control on`. |
| REQ-001: the empty state names `ccl project add` | CLI run over an empty `HOME` | verified | The Projects box held the hint and the Sessions box held `no sessions`. |
| REQ-002: open with no project selected | Key `o` in a pseudo terminal over an empty `HOME` | verified | The status line read `no project selected. Run ccl project add {path}`. |
| REQ-003: close with no session | Key `c` in a pseudo terminal | verified | The status line read `no session to close`. |
| REQ-001: tab switches the list | Key tab in a pseudo terminal | verified | The cursor and heading moved to Sessions. |
| Quit | Key `q` in a pseudo terminal | verified | Exit 0. |
| REQ-002 and REQ-003: a real window opens and closes | Would open a Terminal window | not-verifiable | The run avoids a real window. The backend tests use the fake terminal. |
| REQ-004: snapshot and restore | Fake job in tests | verified (tests) | `TestReq004BackendSnapshotsAndRestores`, `TestReq004SnapshotAndRestoreCallTheBackend` |
| REQ-006: the 2-second refresh | Go tests with a swapped timer | verified (tests) | `TestReq006TheFirstCommandsStartATwoSecondTimer`, `TestReq006ATickReloadsAndSchedulesTheNext` |
| REQ-007: the licence file names every linked module | `go list -deps` in a test | verified | `TestReq007LicenceFileNamesEveryLinkedModule` |

## Observations

- Bubble Tea queries the terminal background when the program starts. A pseudo terminal that doesn't answer delays the first frame by about 5 seconds. A terminal that answers shows the first frame at once. `src/tui/docs/quirks.md` records it.
- The first frame showed `no projects` before the load ended. The agent added a `loading` line and a test.
