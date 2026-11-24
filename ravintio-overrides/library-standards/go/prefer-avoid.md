# Go: library standards for the ccl CLI

> This file overrides `ravintio-zero/standards/library-standards/go/prefer-avoid.md` for this repo. Decision record: ADR-0000001.

## Dependencies

| Concern | Prefer | Avoid | Reason |
|---------|--------|-------|--------|
| Any runtime library | The standard library | Every third-party module | `go.mod` holds no `require` line. A step that needs a module needs a new approval and an ADR. |
| Arguments | `flag` and the `cli` command registry | `cobra`, `urfave/cli` | The command set is small. |
| JSON output | `encoding/json` | Hand-built JSON strings | Every command supports `--json`. |
| Tests | `testing` with table-driven cases | `testify`, `ginkgo` | The standard library needs no module. |
| Logging | Plain messages on stderr | `slog` handlers, `logrus`, `zap` | A short-lived CLI needs no log pipeline. |

## Command rules

- Put each command in its own file in `src/cli/`. Call `Register` from that file's `init` function.
- Put each doctor check in its own file. Call `RegisterCheck` from `init`.
- Print results through `Context.Print`, so `--json` works with no extra code.
- Return `UsageErrorf` for a wrong call. Run exits 2 for it.
- Return a plain error for a runtime failure. Run exits 1 for it.
- Return `ErrReported` after the command printed its own failure. Run exits 1 and prints nothing more.
- Print text to stdout. Print errors to stderr.

## Tests and gates

- Name each test after its requirement, as in `TestReq002DispatchPassesContext`.
- Inject the clock, the operating system, and every command runner. Never call `osascript` or `claude` from a unit test.
- Statement coverage stays at 80% or more. Go reports no branch coverage, so the gate counts statements.
- Run the gates locally before a push:
  1. `gofumpt -l .` prints nothing.
  2. `golangci-lint run ./...` reports 0 issues.
  3. `govulncheck ./...` finds nothing.
  4. `go test -race -coverprofile=cover.out ./...` passes.
  5. `go tool cover -func=cover.out | bash scripts/coverage-gate.sh 80` passes.
  6. `bash scripts/file-gates.sh .` passes.
