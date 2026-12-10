# Security report - 0000120-waiting-sessions-show-how-long

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| A huge `statusUpdatedAt` broke the JSON output of `ccl list` | `src/registry/external.go` | Low | Fixed: the registry drops a time past the year 9999 |
| The registry reads one more field of the session files | `src/registry/external.go` | Low | It parses a whole number only, and no other field reaches `ccl` |

## Checks

- Injection: no new command, query, or template takes the value.
- Credentials: none.
- Path traversal: no new file path.
- Dependencies: none added, and `govulncheck` reports no vulnerability.
- Data exposure: `waitingSince` is a time only.

## Risk register

R-001 and R-002 stay accepted. The code shows `waiting` with no time when the field is absent.

## Overall rating

Low. No critical or high finding.
