# Security report - 0000064-standard-cli-help

**Overall risk rating:** low

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|-----------|
| A help flag skips a command that carries a side effect | `src/cli/cli.go` `Run` | Low | The skip is the wanted behaviour. A table test shows no command runs. Mitigated. |
| A value equal to `-h` or `--help` can't reach a command | `src/cli/help.go` `helpRequested` | Low | No command takes such a value. Not mitigated for a future command. The assumption sits in the risk register. |
| The help text prints user input | `src/cli/help.go` `findPage` | Low | Pages are fixed text. The error for an unknown topic prints the topic through `%q`, which escapes control characters. Mitigated. |
| The usage error hint names the command | `src/cli/cli.go` `finish` | Low | The name comes from the registry, never from the argument text. Mitigated. |
| Dependency risk | `go.mod` | none | The change adds no module. `govulncheck` reports no called vulnerability. |
| Credential handling | whole change | none | The change reads and writes no token. |

## Risk register cross-check

- R-001 (a help flag hides an argument): open by design. No command takes such a value.
- R-002 (coverage): mitigated. Statement coverage is 91.3%.
- R-003 (a page drifts from its command): partly mitigated. A test checks each flag against the usage lines.

## Top actions before production

None.
