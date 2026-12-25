# Test coverage: cli

Statement coverage of the package is 89.3%. The gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001VersionJSON`, `TestReq001VersionText` |
| REQ-002 | `TestReq002*` in `cli_test.go` |
| REQ-003 | `TestReq003*` in `doctor_test.go` |
| Step 12 REQ-003 | `TestReq003*` in `doctor_levels_test.go` and `doctor_checks_test.go` |
| Step 12 REQ-001, REQ-002, REQ-004 | `TestReq001*`, `TestReq002*`, and `TestReq004*` in `install_test.go` |
| Step 12 REQ-005 | `TestReq005*` in `guide_test.go` |
| REQ-004 | `TestReq004*` in `gates_test.go` |
| 0000091 REQ-001 | `TestReq001InstallScript*` in `install_script_test.go`, which builds a stand-in `ccl` |
| 0000091 REQ-002 | `TestReq002Install*` in `warning_test.go` |
| `ccl project` | `TestReq001*`, `TestReq002*`, `TestReq003*`, and `TestReq004*` in `project_test.go`. `TestReq001AddOpensNoWindow` checks that add never calls the opener. |
| `ccl project rename`, and the `tuiBackend` project calls | `TestReq005*` in `project_rename_test.go` |
| `ccl project set`, and the setting in `open`, `resume`, `restore`, and `list` | `TestReq002*`, `TestReq003*`, and `TestReq004*` in `remote_test.go` |
| `ccl repos` removed, `ccl project list` instead | `TestReq002*` in `repos_removed_test.go` |
| `ccl resume {project}` | `TestReq001Resume*` and `TestReq002Resume*` in `resume_test.go` |
| `ccl open {project}` | `TestReq001Open*` and `TestReq002Open*` in `open_test.go` |
| No shipped code names the `.ccl` folder | `TestReq003NoShippedCodeNamesTheCclFolder` in `ccl_folder_guard_test.go` |
| `ccl tui`, the no-argument start, and the backend | `TestReq001*`, `TestReq002*`, `TestReq003*`, `TestReq004*`, and `TestReq005*` in `tui_test.go` |
| Licence file | `TestReq007*` in `licence_test.go` |
| `ccl list` | `TestReq001List*` in `list_test.go` |
| `ccl close` | `TestReq002Close*` and `TestReq003Close*` in `close_test.go` |
| `ccl snapshot` | `TestReq002Snapshot*` in `snapshot_test.go` |
| `ccl restore` | `TestReq003Restore*` in `restore_test.go` |
| 0000137 REQ-001: tests use a temporary home | `TestReq001Guard*` in `main_test.go`. `TestMain` sets `HOME` and `CLAUDE_CONFIG_DIR` to a temporary folder and stops when the ccl data folder resolves outside it. |
| `ccl update`, `ccl restart`, `ccl job-run` | `TestReq004*` in `update_test.go` |
| `ccl hub` | `hub_removed_test.go` checks that the command no longer exists |

| 0000054 REQ-001 | `TestReq001ListRemoves*` in `list_test.go` and `TestReq001ClosePrunes*` in `close_test.go` |
| 0000051 REQ-003 docs | `TestReq003LivingDocs*` in `docs_repos_removed_test.go` |
| 0000054 REQ-002 | `TestReq002ClaudeAuthDetailFromJSON` in `doctor_checks_test.go` |

The `main` function has no test. It holds one statement that calls `cli.Run`.
| 0000064 REQ-001 to REQ-004 | `TestReq001*`, `TestReq002*`, `TestReq003*`, and `TestReq004*` in `help_test.go` |
| 0000090 REQ-001 to REQ-003 | `project_root_test.go` and `tui_default_name_test.go` |
| 0000100 REQ-003 | `TestReq003*` in `clipboard_test.go` |
| 0000108 REQ-002 | `TestReq002BackendFocus*` in `tui_focus_test.go` |
| 0000109 REQ-001 | `TestReq001Notify*` in `notify_test.go` |
| 0000109 REQ-002 | `TestReq002Notify*` in `tui_notify_test.go` |
| 0000110 REQ-001 | `TestReq001List*` in `list_test.go` |
| 0000110 REQ-002 | `TestReq002DropOld*` and `TestReq002Forget*` in `tui_forget_test.go` |
| 0000111 REQ-002 | `TestReq002*` in `external_test.go` |
| 0000134 REQ-001 | `TestReq001ScheduledGovulncheckWorkflow` in `workflow_test.go` |
| 0000123 REQ-001 | `TestReq001CoverageGateRefusesATerminal` in `coverage_terminal_test.go`, on macOS only |
| 0000112 REQ-001 | `TestReq001TrustOffer*` in `project_trust_test.go` |
| 0000112 REQ-002 | `TestReq002Backend*` in `project_trust_test.go` |
| 0000119 REQ-001 | `TestReq001*` in `project_git_test.go` |
| 0000120 REQ-003 | `TestReq003WaitTime` in `wait_test.go` |
| 0000122 REQ-002 | `TestReq002Group*` in `group_test.go` |
| 0000122 REQ-003 | `TestReq003OpenGroup*` in `open_group_test.go` |

Feature 0000121 adds these files:

- `restart_list_test.go`
- `restart_reopen_test.go`
- `restart_tui_sessions_test.go`
- `restart_close_test.go`
