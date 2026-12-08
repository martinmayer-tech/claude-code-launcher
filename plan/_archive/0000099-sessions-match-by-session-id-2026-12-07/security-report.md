---
title: "Security report - 0000099-sessions-match-by-session-id"
summary: "Findings for the session-id match and the hub entry cleanup."
---
# Security report

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| A session id from `sessions.json` is compared with `ps` output only. It reaches no shell or path. | `src/registry/reconcile.go` `namesSession` | Low | Whole-token comparison. Not mitigated further because no sink exists. |
| `RemoveByRepoPath` deletes entries by exact path. A path with no match deletes nothing. | `src/registry/registry.go` | Low | The call passes `{DataDir}/hub` only. |
| `install` writes `sessions.json` through the registry lock and temp-file write. | `src/install/legacy.go` `removeHubEntry` | Low | No direct file access in `install`. |
| No dependency was added. `govulncheck` found no vulnerability. | `go.mod` | Low | None needed. |

**Overall risk:** low. No critical or high finding. Risks R-001 to R-003 in the risk register hold as written.
