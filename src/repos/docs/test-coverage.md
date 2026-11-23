# Test coverage: repos

Statement coverage of the package is 100%. The module gate fails below 80%.

| Requirement | Tests |
|-------------|-------|
| REQ-001 | `TestReq001*` in `config_test.go` |
| REQ-002 | `TestReq002*` in `scan_test.go` |
| REQ-003 | `TestReq003*` in `resolve_test.go` and `config_test.go` |

`TestReq003AmbiguousPrefix` fails the build if an ambiguous prefix resolves.
