# Test coverage: sessions

Statement coverage of the package is 92.3%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `open_test.go`, and `TestReq001*` in `src/cli/open_test.go` |
| REQ-002 | `TestReq002*` in `open_test.go`, and `TestReq002*` in `src/cli/open_test.go` |
| REQ-003 | `TestReq003*` in `open_test.go` |

No test calls `claude` or `osascript`. Tests use the terminal fake and a temporary registry.

The real run needs a claude.ai login and an Automation grant. The unattended step did not run it. The result stays pending until the human records it.
