# Security report - 0000077-project-add-config-only

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| The trust check still guards the save | `src/cli/project.go` `runProjectAdd` | Low | The step leaves `projects.CheckTrusted` before `Store.Add`. `TestReq001AddFailsForUntrustedFolderWithTrustedParent` covers it. Mitigated. |
| The step removes a call and adds no input path | `src/cli/project.go` | none | The change reads no new input and writes no new file. |
| The JSON output drops `sessionId` and `windowId` | `src/cli/project.go` | Low | The output exposes less data. A script that reads those keys breaks, and the chart accepts it. |
| Credential handling | whole change | none | The change reads and writes no token. |

## Risk register cross-check

- R-001 (a doc or test names the old behaviour): mitigated. A grep for old wording finds none.
- R-002 (a script reads the dropped JSON keys): open and accepted by the chart.

## Top actions before production

None.
