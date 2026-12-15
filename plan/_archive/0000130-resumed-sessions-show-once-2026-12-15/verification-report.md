# Verification report

The run built `ccl` and called it against the real registry. It started no server. It had no ccl window with a resumed conversation to observe.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| REQ-001 AC-1: one row after a resume | `TestReq001ExternalHidesASessionOnAnEntryTTY` with a fake prober | verified | The list held only the session on another tty |
| REQ-001 AC-2: a session on another tty | The same test | verified | The session file for pid 200 stayed external |
| REQ-001 AC-3: a failed probe | `TestReq001ExternalKeepsASessionWhenTheProbeFails` | verified | The session stayed external |
| REQ-002 AC-1: the id follows | `TestReq002ReconcileStoresTheIDOfTheSessionFile` | verified | The entry held the file's id and read running |
| REQ-002 AC-2: a second resume | `TestReq002AFollowedEntryStaysLiveAndFollowsAgain` | verified | The entry took the third id |
| REQ-002 AC-3: an exited entry | `TestReq002AnExitedEntryNeverTakesAnID` | verified | The entry kept its id and read exited |
| The real `ps` probe | `ps -o tty=,command= -p {pid}` on a process on ttys000 | verified | It printed the tty name and the command line |
| A process with no tty | The same command on this session's shell | verified | It printed `??`, which the probe treats as no tty |
| `ccl list` against the real registry | `/tmp/ccl-step1 list` | verified | It exited 0 and listed each row once |
| Brief criterion: one row after a resume in a ccl window | none | not-verifiable | The run has no ccl window with a resumed conversation. The tests cover the logic with fake files |
