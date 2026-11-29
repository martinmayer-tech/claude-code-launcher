# Security report - 0000065-tui-bubbletea-v2

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| Three new module paths and their requirements widen the supply chain | `go.mod` | Low | `govulncheck ./...` reports no vulnerability. `THIRD_PARTY_LICENSES.md` lists every linked module, and `TestReq007LicenceFileNamesEveryLinkedModule` checks the list. Mitigated. |
| The module host `charm.land` is new | `go.mod` | Low | The Go checksum database pins each module version in `go.sum`. Not mitigated beyond that. |
| The timing script runs a binary that the caller names | `scripts/time-start.py` | Low | It is a dev tool and runs only the path that its caller passes. The CI workflow does not call it. Mitigated. |
| The capture test writes files to a folder from an environment variable | `src/tui/capture_test.go` `TestCaptureFrames` | Low | The test skips unless the developer sets both variables. It writes only fixed file names. Mitigated. |
| Credential handling | whole change | none | The change reads and writes no token. |

## Risk register cross-check

- R-001 (v2 changes a layout): mitigated. Each of 11 states renders the same text before and after the port. The images wait for `freeze`.
- R-002 (a model test breaks): mitigated. Every assertion passes on v2.
- R-003 (the fallback binary needs signing): not applicable. v2 removed the query, so no fallback exists.
- R-004 (supply chain): mitigated, as in the first finding.

## Top actions before production

None.
