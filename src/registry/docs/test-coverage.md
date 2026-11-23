# Test coverage: registry

Statement coverage of the package is 91.4%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `registry_test.go` |
| REQ-002 | `TestReq002*` in `registry_test.go` |
| REQ-003 | `TestReq003*` in `reconcile_test.go` |
| REQ-004 | `TestReq004*` in `registry_test.go` |

The crash test injects a fault before the rename. The concurrency test runs 20 handles on one folder.
