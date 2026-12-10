# Security report - 0000122-project-groups

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| A group name could reach a path join | `src/projects/group.go` `groupFile` | Low | The name rule runs before every join, and `TestReq001GroupNamesFollowTheNameRule` covers it |
| A hand-edited group file could name a path | `src/projects/group.go` `groupUpdate`, `src/cli/open.go` `runOpenGroup` | Low | Both check each line with the name rule before they use it |
| A hand-edited group file could send terminal control bytes to `ccl group list` | `src/cli/group.go` `runGroupList` | Low | Not mitigated. The file has mode 0600, so only the user can write it. |
| A large group opens many windows | `src/cli/open.go` `runOpenGroup` | Low | Not mitigated. The human chose the list. |

## Credentials, paths, and dependencies

- The step reads no credential and adds no dependency.
- `govulncheck ./...` reports no vulnerabilities.
- Group files have mode 0600, and the folder has mode 0700.

## Risk register

- R-001 mitigated. R-002 and R-003 stay accepted.

## Overall risk

Low. No critical or high finding.
