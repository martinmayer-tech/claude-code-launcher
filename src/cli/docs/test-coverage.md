# Test coverage: cli

Statement coverage of the module is 97.5%. The gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001VersionJSON`, `TestReq001VersionText` |
| REQ-002 | `TestReq002*` in `cli_test.go` |
| REQ-003 | `TestReq003*` in `doctor_test.go` |
| REQ-004 | `TestReq004*` in `gates_test.go` |

The `main` function has no test. It holds one statement that calls `cli.Run`.
