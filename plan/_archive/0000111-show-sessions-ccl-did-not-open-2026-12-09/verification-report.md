# Verification report - 0000111-show-sessions-ccl-did-not-open

## What ran

- The agent ran `go test -race ./...` with coverage. Every package passed, and coverage was 92.1%.
- The agent ran `go test ./...` in a clean clone of `HEAD` with `clean-clone-test.mjs`.
- The agent built the `ccl` binary and ran it with a temporary `HOME`. It held one project folder and four session files. The files ran in the project folder, in another folder, in a subfolder, and for a pid that does not run. Each live file belonged to a background process.

## Criteria

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 to AC-3 | Unit tests | verified | `TestReq001External*` in `src/registry/external_test.go` pass |
| REQ-002 AC-1 | `ccl list` and `ccl list --json` on the real binary | verified | Only the file in the project folder showed. The row read `external-{pid}  running`, ended with `external`, and held `"external": true` in JSON. The other three files showed no row. |
| REQ-002 field limit | A file with an extra `name` field | verified | The output held no `name` |
| REQ-002 no registry write | List the data folder after the run | verified | The folder held no `sessions.json` |
| REQ-002 AC-3 | `ccl close external-{pid}` on the real binary | verified | Exit 1 with `external-{pid} is a session ccl did not open. ccl cannot close it` |
| REQ-002 usage error | `ccl list --nope` | verified | Exit 2 with the list usage line |
| REQ-002 AC-2 | Unit tests with a fake terminal | verified | `TestReq002FocusExternal*` in `src/cli/external_test.go` pass |
| `ps -o tty=` form | Run it on the live Claude Code process and on pid 1 | verified | It printed `ttys001` with padding for the first and `??` for the second. `parseTTY` accepts the first and refuses the second. |
| REQ-003 AC-1 to AC-3 | Unit tests with the fake backend | verified | `TestReq003*` in `src/tui/external_test.go` pass |
| Initiative criterion | `TestReq002ListShowsOnlyExternalsOfAProjectFolder` | verified | With a file in a project folder, one elsewhere, one in a subfolder, and one whose id the registry holds, only the first shows as `external` |
| `enter` on a real external row | Not run | not-verifiable | It needs a signed-in Terminal window and the Automation grant. The unattended run uses the fake terminal. The human presses `enter` on an external row. |
