# Security report - 0000110-clear-exited-sessions

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| A removal deletes the wrong entry | `src/cli/tui_forget.go` `Forget` | Low | The call takes a name, reconciles, and removes only an entry that reads `exited`. `TestReq002ForgetRefusesALiveOrUnknownEntry` checks a live and an unknown name. |
| A concurrent `ccl` process writes while the prune runs | `src/sessions/prune_exited.go` `PruneExited` | Low | Each removal goes through `Registry.Remove`, which takes the registry lock. An entry that another process removed first counts as no removal. |
| A session name in the output | `src/cli/list.go` `runList` | Low | `pruned {name}` prints a name from the local registry on the local terminal. The step builds no path and runs no process from it. |

## Credentials, paths, and dependencies

- The step reads no credential and adds no dependency.
- The step builds no file path from input and runs no process.
- `govulncheck ./...` reports no vulnerabilities.

## Risk register

- R-001 stays accepted. The entry holds only a record of a gone window.
- R-002 holds. `Registry.Remove` takes the lock.
- R-003 holds. The confirmation keeps the session name, not a row position.

## Overall risk

Low. No critical or high finding stays open.
