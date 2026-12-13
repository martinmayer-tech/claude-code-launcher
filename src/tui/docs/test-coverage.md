# Test coverage: tui

Statement coverage of the repo is 92.1%. The gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `model_test.go` |
| REQ-002 | `TestReq002*` in `model_test.go` |
| REQ-003 | `TestReq003*` in `model_test.go` |
| REQ-004 | `TestReq004*` in `model_test.go` |
| REQ-001 to REQ-004 of feature 0000055 (characters) | `TestReq001*` to `TestReq004*` in `characters_test.go` |
| 0000090 REQ-003 | `TestReq003*` in `default_name_test.go` and `src/cli/tui_default_name_test.go` |
| REQ-005 | `TestReq005*` in `src/cli/tui_test.go` |
| REQ-006 | `TestReq006*` in `model_test.go` |
| REQ-007 | `TestReq007*` in `src/cli/licence_test.go` |
| REQ-001 to REQ-007 of feature 0000080 (colour) | `TestReq001*` to `TestReq007*` in `colour_test.go` and `theme_test.go`, and `TestCaptureStatesShowBothVariants` in `capture_test.go` |
| REQ-001 to REQ-004 and REQ-006 to REQ-008 of feature 0000078 (project actions) | `TestReq001*` to `TestReq008*` in `projects_test.go`, `TestFieldEditsText`, and `TestReq005Backend*` in `src/cli/project_rename_test.go` |
| REQ-001 to REQ-003 of feature 0000066 (Piyo and waiting) | `TestReq001*` to `TestReq003*` in `model_test.go` and `characters_test.go`, and `TestReq001Backend*` in `src/cli/tui_test.go` |
| REQ-001, REQ-002 of feature 0000065 (Bubble Tea v2) | `TestReq001*` in `modules_test.go`, and the ported tests in `model_test.go` and `characters_test.go` |
| REQ-001 of feature 0000092 (render script) | `TestReq001RenderScript*` in `render_script_test.go` |
| REQ-001 of feature 0000100 (paste) | `TestReq001*` in `paste_test.go` |
| REQ-002 of feature 0000100 (copy on select) | `TestReq002*` in `select_test.go` |
| REQ-003 of feature 0000100 (clipboard backend) | `TestReq003*` in `src/cli/clipboard_test.go` |
| REQ-003 of feature 0000108 (enter key) | `TestReq003*` in `focus_test.go` |
| REQ-003 of feature 0000109 (waiting marker) | `TestReq003*` in `waiting_test.go` |
| REQ-004 of feature 0000109 (waiting notification) | `TestReq004*` in `notify_test.go` |
| REQ-003 of feature 0000110 (x key and first-load drop) | `TestReq003*` in `forget_test.go` |
| REQ-003 of feature 0000111 (external rows) | `TestReq003*` in `external_test.go` |
| REQ-002 of feature 0000112 (trust offer) | `TestReq002*` in `trust_test.go` |
| REQ-002 of feature 0000119 (git branch) | `TestReq002*` in `branch_test.go` |
| REQ-002 of feature 0000120 (wait time) | `TestReq002WaitTime` in `wait_test.go` |

Feature 0000121 adds `restart_reopen_test.go`.
