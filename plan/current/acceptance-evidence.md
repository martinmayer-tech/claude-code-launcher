# Acceptance evidence - 0000092-script-renders-the-tui-images

- Checks in a clean clone: `go build`, `go vet`, `go test -race`, the coverage gate (92.1%), `gofumpt`, `golangci-lint`, `govulncheck`, `file-gates.sh`, and the backlog index check pass. The repo has no archetype gate. Self-corrections in P3: 0.
- The step skips the pack suite, as the chart row directs.
- Security: no critical or high finding. The run accepts two low findings. The script takes `freeze` from `PATH`, and it follows a symlinked capture.
- Execution: the script rendered the 52 captures of the capture test in about 11 seconds, and 13 archived captures in about 3 seconds. All exit 0. The run verified every criterion.
- CI has no `freeze`, so the real render test runs only on a machine that has it.
- Deviations: the script runs several `freeze` processes at once, because one at a time took 53 seconds. It treats `*-light-*` as light too, beyond the chart's `light-*` row, because the capture test adds a prefix.
- Known gap: the default `freeze` font draws some glyphs as boxes. The help text says so.
- Docs edit pass: 1 cycle, 3 edits in 2 files. `prose-check.mjs check` exit 0.
