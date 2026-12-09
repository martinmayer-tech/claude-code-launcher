# Security report - 0000111-show-sessions-ccl-did-not-open

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| A session file exposes a field beyond the four that `ccl` needs | `src/registry/external.go` `fileExternals.Externals` | Low | The decoder struct names `pid`, `sessionId`, `cwd`, and `status`. `External` holds those four fields, and `TestReq001ExternalHoldsOnlyFourFields` checks the field count. A binary run with a `name` field in the file showed no name. |
| The pid reaches a `ps` call | `src/cli/external.go` `defaultTTYOf` | Low | The pid is an integer that the decoder read. `defaultTTYOf` refuses a pid at or below 0 and passes the value as one argument with no shell. |
| The tty text from `ps` reaches a window match | `src/cli/external.go` `parseTTY` | Low | The text must match `^ttys[0-9]+$`. Any other text returns an error, and the value is never run or used as a path. |
| A session file with a reused pid shows a gone session | `src/registry/external.go` `pidAlive` | Low | The row has no write path. `c`, `x`, `r`, and `ccl close` refuse it, and the registry stores nothing about it. |
| A `cwd` outside the projects shows the work of another folder | `src/cli/external.go` `externalSessions` | Low | A row shows only when the cleaned `cwd` equals a project folder. A subfolder and an unknown folder add no row. |
| A path built from input | none | none | The reader lists one fixed folder and joins only names that `os.ReadDir` returned. The step builds no path from a field of a file. |

## Credentials, paths, and dependencies

- The step reads no credential and adds no dependency.
- `govulncheck ./...` reports no vulnerabilities.

## Risk register

- R-001 stays accepted. A changed file format skips the file and adds no row.
- R-002 holds. No key writes or closes an external row.
- R-003 holds. A test pins the four fields.
- R-004 holds. `FocusExternal` returns an error that names the session when no window has the tty.

## Overall risk

Low. No critical or high finding stays open.
