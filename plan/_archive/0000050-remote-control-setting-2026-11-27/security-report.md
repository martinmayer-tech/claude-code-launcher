# Security report - 0000050-remote-control-setting

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| A read fault or unknown text could turn Remote Control on | `src/projects/store.go` `readRemoteControl`, `src/cli/project.go` `remoteControlFor` | Low | Only the text `on` returns true. A missing, unreadable, or other value returns false. A failed store read or an unmatched folder returns false. `TestReq001OnlyOnTurnsItOn`, `TestReq001UnreadableFileMeansOff`, and `TestReq003UnreadableProjectStoreMeansOff` cover each case. Mitigated. |
| A project name with a path separator reaches the setting write | `src/projects/store.go` `SetRemoteControl` | Low | `SetRemoteControl` calls `Get`, which applies the name rule before any join. `TestReq001SetOnUnknownProjectFails` covers `../x`. Mitigated. |
| A torn write leaves a half-written setting file | `src/projects/store.go` `SetRemoteControl` | Low | The write goes through a temp file and a rename. A half-written file would read as off. Mitigated. |
| Setting file permissions | `src/projects/store.go` `SetRemoteControl` | Low | The file has mode `0600`. Mitigated. |
| The hub reopens with Remote Control on | `src/lifecycle/job.go` `reopen` | Low | This keeps the hub's existing behaviour until step 5 removes it. The setting never turns it off or on for another session. Accepted. |
| Dependency risk | `go.mod` | none | No new module. `govulncheck` reports no vulnerability. |
| Credential handling | whole change | none | The change reads no token and writes none. |

## Risk register cross-check

- R-001 (a fault turns the flag on): mitigated.
- R-002 (a lookup miss): the code leaves it open. A miss keeps Remote Control off, which is private.
- R-003 (an old entry has no field): mitigated by `TestReq003EntryWithoutRemoteControlFieldReadsFalse`.

## Top actions before production

None.
