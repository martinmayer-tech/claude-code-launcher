# Verification report: 0000090-project-names-from-path

## Setup

The agent built `ccl` from the branch and ran it with a temporary `HOME` that held trusted test folders. `expect` drove `ccl tui` in a pseudo-terminal. No real user data changed.

## Requirement coverage

| Criterion | Tests |
|-----------|-------|
| REQ-001 AC-1 default | `TestReq001RootDefaultsToHomeD`, `TestReq001ProjectRootPrintsTheDefault` |
| REQ-001 AC-2 set | `TestReq001SetRootSavesAPrivateFile`, `TestReq001ProjectRootSavesAnAbsoluteFolder` |
| REQ-001 AC-3 bad input | `TestReq001BadRootFileFailsAndNamesIt`, `TestReq001ProjectRootRefusesBadInput` |
| REQ-002 AC-1 nested | `TestReq002DefaultName`, `TestReq002AddNamesAProjectAfterItsPath` |
| REQ-002 AC-2 direct and outside | `TestReq002AddNamesAProjectAfterItsPath` |
| REQ-002 AC-3 override | `TestReq002AddUsesTheSetRootAndNameOverrides` |
| REQ-003 AC-1 same name | `TestReq003NamePromptTakesTheBackendDefaultName`, `TestReq003BackendDefaultNameMatchesProjectAdd` |
| REQ-003 AC-2 error | `TestReq003NamePromptTakesTheBackendDefaultName`, `TestReq003BackendDefaultNameReportsABadRootFile` |

## Observed behaviour

| Criterion | Method | Outcome | Evidence |
|-----------|--------|---------|----------|
| REQ-001 AC-1 | `ccl project root` with no file | verified | Printed `{HOME}/d`, exit 0 |
| REQ-001 AC-2 | Set a folder, then read it | verified | Printed the folder both times, file mode 600 |
| REQ-001 AC-3 | Missing folder, then a relative `root` file | verified | Exit 1 each time, and the error named the path |
| REQ-002 AC-1 | Add `d/ravintio/zero` | verified | Added `ravintio-zero` |
| REQ-002 AC-2 | Add `d/solo` and `other/app` | verified | Added `solo` and `app` |
| REQ-002 AC-3 | Add `d/x/y --name demo` | verified | Added `demo` |
| REQ-003 AC-1 | TUI add, path, then enter on the offered name | verified | `ccl project list` showed `ravintio-zero` |
| REQ-003 AC-2 | TUI add with a relative `root` file | verified | The screen showed the `root` file error and the name prompt |
