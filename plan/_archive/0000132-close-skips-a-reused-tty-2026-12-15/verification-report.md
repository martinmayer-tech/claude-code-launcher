# Verification report

The run started no server and opened no Terminal window. It ran the Go tests, which drive `Closer.Close` against the terminal fake, a temporary registry, and fake processes.

| Criterion | Method | Outcome | Observation |
|-----------|--------|---------|-------------|
| AC-1: reused tty | `go test ./src/sessions -run TestReq001ExitedRowSkipsReusedTTY -v` | verified | The shell window on the old tty stayed open and the entry read `exited`. The test failed before the code change. |
| AC-2: matching window | `go test ./src/sessions -run TestReq001ExitedRowClosesWindowByIDAndTitle -v` | verified | The window with the entry window id and a `ccl:api:` title closed. |
| AC-2: other title | `go test ./src/sessions -run TestReq001ExitedRowIgnoresWindowIDWithOtherTitle -v` | verified | A window with the entry window id and another session title stayed open. |
| AC-3: running row | `go test ./src/sessions -run TestReq001RunningRowFindsWindowByTTY -v` | verified | A running entry with a stale window id still closed the window on its tty. |
| Real Terminal window | none | not-verifiable | A real window needs a Terminal Automation grant. The human records that run, as `src/sessions/docs/quirks.md` states. |
