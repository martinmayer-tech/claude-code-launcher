# Test coverage: install

Statement coverage of the package is above 90%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `install_test.go`, and `TestReq001*` in `src/cli/install_test.go` |
| REQ-002 | `TestReq002*` in `uninstall_test.go`, and `TestReq002*` in `src/cli/install_test.go` |
| REQ-003 | `TestReq003*` in `src/cli/doctor_levels_test.go` and `src/cli/doctor_checks_test.go` |
| REQ-004 | `TestReq004*` in `probe_test.go`, and `TestReq004*` in `src/cli/install_test.go` |
| REQ-005 | `TestReq005*` in `src/cli/guide_test.go` |

The tests use a fake runner, `terminal.Fake`, and a temporary HOME. No test calls `codesign`, `launchctl`, `claude`, or `osascript`.

The real probes need an Automation grant and a claude.ai login. The unattended step did not run them. The result stays pending until the human records it.
