# Test coverage: terminal

Statement coverage of the package is 91.8%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `terminal_test.go` |
| REQ-002 | `TestReq002*` in `launcher_test.go` |
| REQ-003 | `TestReq003*` in `osascript_test.go` |
| REQ-004 | `TestReq004*` in `osascript_test.go` |
| REQ-005 | `TestReq005*` in `contract_test.go` and `emulator_test.go` |
| Step 6 REQ-004 | `TestReq004*` in `list_send_test.go` |

The contract suite runs three ways:

| Target | When | Status |
|--------|------|--------|
| The fake | Every run | Passes in CI |
| The adapter with an emulated Terminal runner | Every run | Passes in CI |
| The adapter with real Terminal | Only when `CCL_E2E=1` | Skipped in CI. Human-verified. |

The real run needs a Terminal Automation grant. The unattended step did not run it. The result stays pending until the human records it.
