# Security report - 0000049-project-config

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| A project name could carry a path separator into a path join | `src/projects/store.go` `folder`, `src/cli/project.go` `runProjectAdd` | Low | The name rule `^[A-Za-z0-9._-]+$` runs before any join in `Add`, `Get`, and `Remove`. `TestReq002InvalidNamesFailBeforeAnyJoin` and `TestReq002AddUsageErrors` cover `../x`. Mitigated. |
| The trust check reads a file that Claude Code owns | `src/projects/trust.go` `CheckTrusted` | Low | The check opens the file read only, fails closed, and copies no value out except the folder path in an error. Mitigated. |
| A hand-edited `path` file holds a bad path | `src/projects/store.go` `Get` | Low | `Get` rejects a relative path and `List` names the folder. Mitigated. |
| Project data permissions | `src/projects/store.go` `Add` | Low | The folder has mode `0700` and the file `0600`. Mitigated. |
| Dependency risk | `go.mod` | none | No new module. `govulncheck` reports no vulnerability. |
| Credential handling | whole change | none | The change reads no token and writes none. |

## Risk register cross-check

- R-001 (layout change): the code leaves it open. The check fails closed and names the key.
- R-002 (path separator): mitigated.
- R-003 (name race): mitigated by `os.Mkdir`.

## Top actions before production

None.
