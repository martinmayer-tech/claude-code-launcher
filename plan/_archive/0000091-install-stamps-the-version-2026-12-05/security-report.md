# Security report: 0000091-install-stamps-the-version

Overall risk: low. The change has no critical or high finding.

## Findings

| Finding | Location | Severity | Mitigation |
|---------|----------|----------|------------|
| A tag name reaches the linker flags | `scripts/install.sh:12` | Low | Mitigated. A tag outside the version pattern stops the script before the build. |
| The script builds and runs the code of the checkout | `scripts/install.sh:21` | Low | Not mitigated. This is the purpose of the script, and a plain `go build` carries the same trust. |

## Other checks

- Credentials: the change reads and writes none.
- Paths: the script builds into a `mktemp -d` folder and removes it on exit.
- Dependencies: the change adds none. `govulncheck` finds no vulnerability.
- Data exposure: the warning is a fixed string.

## Risk register

- R-001: mitigated by the error that names `git fetch --tags`.
- R-002: mitigated by the version pattern.
- R-003: mitigated in the tests by a stand-in `ccl`.

## Actions before production

None.
