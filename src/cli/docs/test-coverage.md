# Test coverage: cli

Statement coverage of the module is 98.6%. The gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001VersionJSON`, `TestReq001VersionText` |
| REQ-002 | `TestReq002*` in `cli_test.go` |
| REQ-003 | `TestReq003*` in `doctor_test.go` |
| REQ-004 | `TestReq004*` in `gates_test.go` |
| `ccl repos` | `TestReq001Repos*`, `TestReq002Repos*`, and `TestReq003Repos*` in `repos_test.go` |
| `ccl open` | `TestReq001Open*` and `TestReq002Open*` in `open_test.go` |
| `ccl hub start` | `TestReq002Hub*` and `TestReq003Hub*` in `hub_test.go` |

The `main` function has no test. It holds one statement that calls `cli.Run`.
