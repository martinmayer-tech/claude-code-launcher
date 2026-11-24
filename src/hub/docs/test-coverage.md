# Test coverage: hub

Statement coverage of the package is 86.7%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `files_test.go` |
| REQ-002 | `TestReq002*` in `start_test.go`, and `TestReq002*` in `src/cli/hub_test.go` |
| REQ-003 | `TestReq003*` in `start_test.go`, and `TestReq003*` in `src/cli/hub_test.go` |
| REQ-004 | `TestReq004*` in `start_test.go` |

No test calls `claude` or `osascript`. Tests use the terminal fake, a fake process list, and a temporary registry.

The real run needs a claude.ai login and an Automation grant. The unattended step did not run it. The result stays pending until the human records it.
