## Acceptance evidence

- Checks: format, lint, vulnerability scan, race tests, the 80% coverage gate (92.2%), file gates, and a clean-clone test run pass. One self-correction.
- Security: no critical or high finding. The agent fixed one low finding (`src/registry/external.go`).
- Execution: a built `ccl` showed `waiting 3h` in `ccl list` and in the TUI for an external session. `--json` held `waitingSince` only where a start existed.
- Not verifiable by execution: the 12-minute wait of a `ccl` session needs a real Terminal window. Tests cover it (`src/cli/wait_test.go`, `src/tui/wait_test.go`).
- Docs edit pass: one rewording in `docs/user-guide.md`, `prose-check.mjs` exit 0.
