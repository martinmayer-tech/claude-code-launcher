# Acceptance evidence - 0000090-project-names-from-path

## Checks

| Check | Result |
|-------|--------|
| Library audit | No new module |
| `gofumpt`, `golangci-lint`, `govulncheck` | Clean in a clean clone |
| `go test -race ./...` | Every package passed, 0 new failures against an empty baseline |
| Coverage | 92.1% of statements, threshold 80% |
| `scripts/file-gates.sh` | Passed |
| Archetype gates | None installed |
| `ccl --help` timing | Slowest of 5 runs 0.191 s, limit 0.5 s |

Self-correction cycles in validation: 0.

## Security

No critical or high finding. One low finding and one informational note cover how `ccl` prints and reads the `root` path (`src/projects/root.go`, `src/cli/project.go`).

## Execution

A built binary with a temporary home folder met all eight acceptance criteria. The TUI add prompt held `tui-pane` for `~/d/tui/pane` in a pseudo terminal. No criterion is unverifiable. No program was missing.

## Docs edit pass

One cycle. It edited `docs/component-registry.md`, `docs/user-guide.md`, and the changelog. `prose-check` exited 0.
