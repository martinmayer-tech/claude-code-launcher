# Verification report - 0000109-waiting-sessions-stand-out

## What ran

- The agent ran `go test -race ./...` with coverage. Every package passed.
- The agent ran `go test ./...` in a clean clone of `HEAD` with `clean-clone-test.mjs`.
- The agent compiled the notification script with `osacompile`, and ran a stand-in script through `/usr/bin/osascript` to check that arguments after `--` reach `argv`.

## Criteria

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 to AC-3 | Unit tests | verified | `TestReq001*` in `src/projects/notify_test.go` and `src/cli/notify_test.go` pass |
| REQ-002 AC-1 to AC-3 | Unit tests with a swapped runner | verified | `TestReq002Notify*` in `src/cli/tui_notify_test.go` pass |
| REQ-002 script behaviour | `osacompile`, then `osascript` with `--` and two arguments | verified | The script compiles. The stand-in script returned both arguments in order. |
| REQ-003 AC-1 to AC-3 | Unit tests with the fake backend | verified | `TestReq003*` in `src/tui/waiting_test.go` pass |
| REQ-004 AC-1 to AC-3 | Unit tests with the fake backend | verified | `TestReq004*` in `src/tui/notify_test.go` pass |
| Initiative criterion 1 | `TestReq004OneChangeSendsOneNotification` | verified | One notification after `running` to `waiting`, none after the second refresh |
| Initiative criterion 2 | `TestReq004SettingOffSendsNone` and `TestReq002NotifyEnabledReadsTheSetting` | verified | With the `notify` file at `off`, no notification goes out |
| A banner on a real desktop | Not run | not-verifiable | A banner needs a signed-in desktop and an allowed notification setting. The unattended run shows none. The human runs `ccl` and moves a session to `waiting`. |
